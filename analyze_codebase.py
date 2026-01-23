import os
import re
import sys

FOCUS_DIRS = ["internal/core", "internal/cmd", "internal/ai", "pkg/ui"]
IGNORE_DIRS = ["vendor", "templates", "cli", "data"]

def is_ignored(path):
    for ignore in IGNORE_DIRS:
        if ignore in path.split(os.sep):
            return True
    return False

def count_lines_and_find_issues(filepath):
    with open(filepath, 'r', encoding='utf-8') as f:
        lines = f.readlines()

    issues = {
        "long_functions": [],
        "missing_godoc": [],
        "global_mutable": [],
        "bad_error_msg": [],
        "unsafe_permissions": [],
        "unsafe_exec": [],
        "unsafe_http": [],
        "append_in_loop": [],
        "hardcoded_secrets": []
    }

    in_function = False
    func_start_line = 0
    func_name = ""
    brace_count = 0

    loop_depth = 0

    last_comment_line = -2

    for i, line in enumerate(lines):
        stripped = line.strip()

        # Track comments for Godoc check
        if stripped.startswith("//"):
            if last_comment_line == i - 1:
                last_comment_line = i
            else:
                last_comment_line = i

        # Check for global vars (heuristic: not in function, starts with 'var ')
        if not in_function and stripped.startswith("var ") and "(" not in stripped:
             # simple check, might catch var ( ... ) block start too if valid
             issues["global_mutable"].append((i+1, stripped))

        # Check for function start
        # func Name( or func (r Receiver) Name(
        func_match = re.match(r'^func\s+(?:\([^)]+\)\s+)?(\w+)\s*\(', line)
        if func_match:
            in_function = True
            func_start_line = i
            func_name = func_match.group(1)
            brace_count = line.count('{') - line.count('}')

            # Check Godoc for exported functions
            if func_name[0].isupper():
                if last_comment_line != i - 1:
                    issues["missing_godoc"].append((i+1, func_name))

        elif in_function:
            brace_count += line.count('{') - line.count('}')

            # Loop detection (simple)
            if re.search(r'\bfor\b', stripped):
                loop_depth += 1
            if stripped == "}" and loop_depth > 0:
                 # This is very rough, assumes loop ends with } on its own line or mixed
                 # Just a heuristic to reduce loop depth count roughly
                 # But brace counting handles function end.
                 # Let's just look for 'append' inside a likely loop block
                 pass

            # Check for append in loop
            # We don't track loop depth accurately with regex alone easily,
            # so we'll just flag 'append' if we see 'for' in the file previously and haven't closed function
            # Better: just look for 'for' and 'append' in same function? No.
            # Let's just regex for append calls and if we are inside a 'for' block.
            # Too complex for simple regex state machine without full parser.
            # Alternative: Look for `for ... { ... append ... }` pattern is hard across lines.
            # I will just check if line has 'append(' and 'for' was seen recently? No.
            # Let's skip complex 'append in loop' for this script and rely on manual review or just flagging 'append' inside functions that have 'for'.

            if brace_count <= 0:
                in_function = False
                # Check line count
                length = i - func_start_line + 1
                if length > 50:
                    issues["long_functions"].append((func_start_line+1, func_name, length))
                loop_depth = 0 # reset

        # General line checks

        # Error capitalization
        # fmt.Errorf("Something") or errors.New("Something")
        err_match = re.search(r'(?:fmt\.Errorf|errors\.New)\("([A-Z][^"]*)"\)', line)
        if err_match:
            issues["bad_error_msg"].append((i+1, err_match.group(1)))

        # Unsafe permissions
        # Look for 0644, 0666, 0777 etc, or 0o...
        # We want to flag if it IS NOT 0600, 0o600, 0700, 0o700, 0755, 0o755
        # Actually user said "Unsafe file permissions (not 0o600 or 0o755)"
        # So we flag permissions that are explicitly set and look unsafe.
        # Regex for octal permissions
        perm_match = re.search(r'\b0[oO]?[0-7]{3}\b', line)
        if perm_match:
            perm = perm_match.group(0)
            # Normalize to check
            val = int(perm.replace('o', '').replace('O', ''), 8)
            # Accepted: 0600 (384), 0700 (448), 0755 (493)
            # Maybe 0644 (420) is common for public files, but user spec is strict?
            # User said "not 0o600 or 0o755". I will flag anything else.
            if val not in [0o600, 0o755, 0o700]: # 700 is implied safe for dirs usually if 600 is for files
                 issues["unsafe_permissions"].append((i+1, perm))

        # Unsafe Exec
        if 'exec.Command' in line and 'CommandContext' not in line:
            issues["unsafe_exec"].append((i+1, line.strip()))

        # Unsafe HTTP
        if ('http.Get' in line or 'http.Post' in line) and 'context' not in line.lower():
             issues["unsafe_http"].append((i+1, line.strip()))

        # Secrets
        if re.search(r'(?i)(api_?key|password|token|secret)\s*[:=]\s*"[^"]+"', line):
            # exclude placeholders
            if "TODO" not in line and "EXAMPLE" not in line and "YOUR_" not in line:
                 issues["hardcoded_secrets"].append((i+1, line.strip()))

    return issues

def main():
    all_issues = {}

    for root, dirs, files in os.walk("."):
        # Filter directories
        if is_ignored(root):
            continue

        # Check if strictly within focus dirs (or subdirs of them)
        is_focus = False
        for focus in FOCUS_DIRS:
            if root.startswith("./" + focus) or root == "./" + focus or root.startswith(focus) or root == focus:
                is_focus = True
                break

        if not is_focus:
            continue

        for file in files:
            if file.endswith(".go"):
                filepath = os.path.join(root, file)
                file_issues = count_lines_and_find_issues(filepath)
                if any(file_issues.values()):
                    all_issues[filepath] = file_issues

    # Print Report
    print("ANALYSIS REPORT")
    print("===============")

    for filepath, issues in all_issues.items():
        printed_file = False

        if issues["long_functions"]:
            if not printed_file: print(f"\nFile: {filepath}"); printed_file = True
            for line, name, length in issues["long_functions"]:
                print(f"  [Code Quality] Function '{name}' too long ({length} lines) at line {line}")

        if issues["missing_godoc"]:
            if not printed_file: print(f"\nFile: {filepath}"); printed_file = True
            for line, name in issues["missing_godoc"]:
                print(f"  [Go Best Practices] Exported function '{name}' missing Godoc at line {line}")

        if issues["global_mutable"]:
            if not printed_file: print(f"\nFile: {filepath}"); printed_file = True
            for line, content in issues["global_mutable"]:
                print(f"  [Code Quality] Global mutable state detected at line {line}: {content}")

        if issues["bad_error_msg"]:
            if not printed_file: print(f"\nFile: {filepath}"); printed_file = True
            for line, msg in issues["bad_error_msg"]:
                print(f"  [Go Best Practices] Error message starts with capitalized string at line {line}: \"{msg}\"")

        if issues["unsafe_permissions"]:
            if not printed_file: print(f"\nFile: {filepath}"); printed_file = True
            for line, perm in issues["unsafe_permissions"]:
                print(f"  [Security] Potentially unsafe permission '{perm}' at line {line}")

        if issues["unsafe_exec"]:
            if not printed_file: print(f"\nFile: {filepath}"); printed_file = True
            for line, content in issues["unsafe_exec"]:
                print(f"  [Security] exec.Command without context at line {line}")

        if issues["unsafe_http"]:
            if not printed_file: print(f"\nFile: {filepath}"); printed_file = True
            for line, content in issues["unsafe_http"]:
                print(f"  [Security] HTTP call without context at line {line}")

        if issues["hardcoded_secrets"]:
            if not printed_file: print(f"\nFile: {filepath}"); printed_file = True
            for line, content in issues["hardcoded_secrets"]:
                print(f"  [Security] Potential hardcoded secret at line {line}")

if __name__ == "__main__":
    main()
