import os
import re

def analyze_file(filepath):
    try:
        with open(filepath, 'r') as f:
            lines = f.readlines()
    except Exception as e:
        print(f"Error reading {filepath}: {e}")
        return

    current_func = None
    func_start = 0

    for i, line in enumerate(lines):
        # Check for function definition
        match = re.match(r'^func ([A-Z]\w*)', line)
        if not match:
             match = re.match(r'^func \([^)]+\) ([A-Z]\w*)', line)

        if match:
            func_name = match.group(1)
            current_func = func_name
            func_start = i

            # Check for Godoc
            if i > 0 and not lines[i-1].strip().startswith('//'):
                print(f"Missing Godoc: {func_name} in {filepath}")
            elif i == 0:
                print(f"Missing Godoc: {func_name} in {filepath}")

        if current_func:
            if line.strip() == '}':
                length = i - func_start + 1
                if length > 50:
                    print(f"Long function: {current_func} ({length} lines) in {filepath}")
                current_func = None

def main():
    focus_dirs = ['internal', 'pkg/ui']
    for root, dirs, files in os.walk('.'):
        # Filter directories
        # We want to process ./internal/... and ./pkg/ui/...
        # os.walk('.') gives root as '.', then './internal', etc.

        # Check if we should ignore this directory
        if 'vendor' in root or 'templates' in root or 'cli' in root or 'data' in root:
            continue

        # Check if we are in a focus directory
        should_process = False
        for d in focus_dirs:
            if root.startswith(f"./{d}") or root == d or root.startswith(d):
                should_process = True
                break

        if not should_process:
            continue

        for file in files:
            if file.endswith('.go') and not file.endswith('_test.go'):
                analyze_file(os.path.join(root, file))

if __name__ == '__main__':
    main()
