import os
import re

def analyze_file(filepath):
    with open(filepath, 'r') as f:
        lines = f.readlines()

    functions = []
    current_func = None
    func_start = 0

    exported_funcs = []

    for i, line in enumerate(lines):
        # Check for function definition
        match = re.match(r'^func ([A-Z]\w*)', line) # Method checks are harder, simpler for now
        if not match:
            # Check methods: func (r *Receiver) MethodName(...)
             match = re.match(r'^func \([^)]+\) ([A-Z]\w*)', line)

        if match:
            func_name = match.group(1)
            current_func = func_name
            func_start = i

            # Check for Godoc
            if i > 0 and not lines[i-1].strip().startswith('//'):
                print(f"Missing Godoc: {func_name} in {filepath}")

        if current_func:
            if line.strip() == '}':
                # Primitive end detection, assumes formatted code
                length = i - func_start + 1
                if length > 50:
                    print(f"Long function: {current_func} ({length} lines) in {filepath}")
                current_func = None

def main():
    focus_dirs = ['internal', 'pkg/ui']
    for root, dirs, files in os.walk('.'):
        if not any(root.startswith(d) or root == d for d in focus_dirs):
            continue
        if 'vendor' in root or 'templates' in root or 'cli' in root or 'data' in root:
            continue

        for file in files:
            if file.endswith('.go') and not file.endswith('_test.go'):
                analyze_file(os.path.join(root, file))

if __name__ == '__main__':
    main()
