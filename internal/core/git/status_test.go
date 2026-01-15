package git

import (
	"reflect"
	"testing"
)

// TestParseStatus_Detailed provides more comprehensive tests for ParseStatus
// than the existing ones in git_test.go, focusing on edge cases and the refactored logic.
func TestParseStatus_Detailed(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  *Status
	}{
		{
			name: "mixed_changes",
			input: `# branch.oid 1234567
# branch.head main
# branch.upstream origin/main
# branch.ab +1 -1
1 .M N... 100644 100644 100644 hash1 hash2 file1.go
1 M. N... 100644 100644 100644 hash1 hash2 file2.go
2 R. N... 100644 100644 100644 hash1 hash2 R100 old.go new.go
? untracked.txt
`,
			want: &Status{
				Branch:  "main",
				Remote:  "origin/main",
				Ahead:   1,
				Behind:  1,
				IsClean: false,
				Modified: []FileChange{
					{Path: "file1.go", Status: ".M"},
				},
				Staged: []FileChange{
					{Path: "file2.go", Status: "M."},
					{Path: "new.go", Status: "R."},
				},
				Untracked: []FileChange{
					{Path: "untracked.txt", Status: "?"},
				},
				Deleted: []FileChange{},
			},
		},
		{
			name: "detached_head",
			input: `# branch.oid 1234567
# branch.head (detached)
`,
			want: &Status{
				Branch:    "(detached)",
				IsClean:   true,
				Modified:  []FileChange{},
				Staged:    []FileChange{},
				Untracked: []FileChange{},
				Deleted:   []FileChange{},
			},
		},
		{
			name: "no_upstream",
			input: `# branch.oid 1234567
# branch.head new-feature
`,
			want: &Status{
				Branch:    "new-feature",
				IsClean:   true,
				Modified:  []FileChange{},
				Staged:    []FileChange{},
				Untracked: []FileChange{},
				Deleted:   []FileChange{},
			},
		},
		{
			name: "conflicts",
			input: `# branch.head main
u UU N... 100644 100644 100644 100644 hash1 hash2 hash3 conflict.txt
`,
			want: &Status{
				Branch:       "main",
				IsClean:      false,
				HasConflicts: true,
				Modified:     []FileChange{},
				Staged:       []FileChange{},
				Untracked:    []FileChange{},
				Deleted:      []FileChange{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseStatus(tt.input)

			if got.Branch != tt.want.Branch {
				t.Errorf("Branch = %q, want %q", got.Branch, tt.want.Branch)
			}
			if got.Remote != tt.want.Remote {
				t.Errorf("Remote = %q, want %q", got.Remote, tt.want.Remote)
			}
			if got.Ahead != tt.want.Ahead {
				t.Errorf("Ahead = %d, want %d", got.Ahead, tt.want.Ahead)
			}
			if got.Behind != tt.want.Behind {
				t.Errorf("Behind = %d, want %d", got.Behind, tt.want.Behind)
			}
			if got.IsClean != tt.want.IsClean {
				t.Errorf("IsClean = %v, want %v", got.IsClean, tt.want.IsClean)
			}
			if got.HasConflicts != tt.want.HasConflicts {
				t.Errorf("HasConflicts = %v, want %v", got.HasConflicts, tt.want.HasConflicts)
			}

			// Helper to compare slices independent of order if needed, but here order is deterministic based on input
			if !reflect.DeepEqual(got.Modified, tt.want.Modified) {
				t.Errorf("Modified = %v, want %v", got.Modified, tt.want.Modified)
			}
			if !reflect.DeepEqual(got.Staged, tt.want.Staged) {
				t.Errorf("Staged = %v, want %v", got.Staged, tt.want.Staged)
			}
			if !reflect.DeepEqual(got.Untracked, tt.want.Untracked) {
				t.Errorf("Untracked = %v, want %v", got.Untracked, tt.want.Untracked)
			}
		})
	}
}
