package git

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Repository represents a git repository
type Repository struct {
	Path   string
	branch string // cached
}

// Status represents parsed git status
type Status struct {
	Branch       string
	Remote       string
	Ahead        int
	Behind       int
	Staged       []FileChange
	Modified     []FileChange
	Untracked    []FileChange
	Deleted      []FileChange
	HasConflicts bool
	IsClean      bool
}

// FileChange represents a changed file
type FileChange struct {
	Path   string
	Status string // M, A, D, R, C, U, ?
}

// Commit represents a git commit
type Commit struct {
	Hash      string
	ShortHash string
	Author    string
	Email     string
	Date      string
	Message   string
	Graph     string // For log --graph
}

// BranchInfo represents branch information
type BranchInfo struct {
	Name      string
	IsCurrent bool
	IsRemote  bool
	Upstream  string
}

// Open opens a git repository at path
func Open(path string) (*Repository, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	if !IsRepo(absPath) {
		return nil, fmt.Errorf("not a git repository: %s", absPath)
	}

	return &Repository{Path: absPath}, nil
}

// OpenCurrent opens the git repository in current directory
func OpenCurrent() (*Repository, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	return Open(cwd)
}

// IsRepo checks if path is a git repository
func IsRepo(path string) bool {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	cmd.Dir = path
	return cmd.Run() == nil
}

// run executes a git command and returns output
func (r *Repository) run(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = r.Path

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg == "" {
			errMsg = err.Error()
		}
		return "", fmt.Errorf("%s", errMsg)
	}

	return strings.TrimSpace(stdout.String()), nil
}

// Status returns parsed git status
func (r *Repository) Status(ctx context.Context) (*Status, error) {
	output, err := r.run(ctx, "status", "--porcelain=v2", "--branch")
	if err != nil {
		return nil, err
	}

	return ParseStatus(output), nil
}

// CurrentBranch returns the current branch name
func (r *Repository) CurrentBranch(ctx context.Context) string {
	if r.branch != "" {
		return r.branch
	}

	branch, err := r.run(ctx, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return ""
	}

	r.branch = branch
	return branch
}

// Commit creates a new commit
func (r *Repository) Commit(ctx context.Context, message string, all bool) error {
	var args []string
	if all {
		args = []string{"commit", "-a", "-m", message}
	} else {
		args = []string{"commit", "-m", message}
	}

	_, err := r.run(ctx, args...)
	return err
}

// Add stages files
func (r *Repository) Add(ctx context.Context, files ...string) error {
	if len(files) == 0 {
		files = []string{"."}
	}
	args := append([]string{"add"}, files...)
	_, err := r.run(ctx, args...)
	return err
}

// Push pushes to remote
func (r *Repository) Push(ctx context.Context, force bool) error {
	args := []string{"push"}
	if force {
		args = append(args, "--force-with-lease")
	}
	_, err := r.run(ctx, args...)
	return err
}

// Pull pulls from remote
func (r *Repository) Pull(ctx context.Context) error {
	_, err := r.run(ctx, "pull", "--ff-only")
	return err
}

// Fetch fetches from remote
func (r *Repository) Fetch(ctx context.Context) error {
	_, err := r.run(ctx, "fetch", "--all", "--prune")
	return err
}

// Log returns commit history
func (r *Repository) Log(ctx context.Context, count int) ([]Commit, error) {
	format := "--format=%H|%h|%an|%ae|%ar|%s"
	output, err := r.run(ctx, "log", fmt.Sprintf("-%d", count), format, "--no-merges")
	if err != nil {
		return nil, err
	}

	return ParseLog(output), nil
}

// LogGraph returns commit history with graph
func (r *Repository) LogGraph(ctx context.Context, count int) (string, error) {
	return r.run(ctx, "log", fmt.Sprintf("-%d", count), "--oneline", "--graph", "--decorate", "--all")
}

// ListBranches returns all branches
func (r *Repository) ListBranches(ctx context.Context) ([]BranchInfo, error) {
	output, err := r.run(ctx, "branch", "-a", "-v")
	if err != nil {
		return nil, err
	}

	return ParseBranches(output), nil
}

// CreateBranch creates a new branch
func (r *Repository) CreateBranch(ctx context.Context, name string) error {
	_, err := r.run(ctx, "branch", name)
	return err
}

// SwitchBranch switches to a branch
func (r *Repository) SwitchBranch(ctx context.Context, name string) error {
	_, err := r.run(ctx, "checkout", name)
	return err
}

// CreateAndSwitch creates and switches to a new branch
func (r *Repository) CreateAndSwitch(ctx context.Context, name string) error {
	_, err := r.run(ctx, "checkout", "-b", name)
	return err
}

// DeleteBranch deletes a branch
func (r *Repository) DeleteBranch(ctx context.Context, name string, force bool) error {
	flag := "-d"
	if force {
		flag = "-D"
	}
	_, err := r.run(ctx, "branch", flag, name)
	return err
}

// Stash stashes current changes
func (r *Repository) Stash(ctx context.Context, message string) error {
	args := []string{"stash", "push"}
	if message != "" {
		args = append(args, "-m", message)
	}
	_, err := r.run(ctx, args...)
	return err
}

// StashPop pops the latest stash
func (r *Repository) StashPop(ctx context.Context) error {
	_, err := r.run(ctx, "stash", "pop")
	return err
}

// StashList lists all stashes
func (r *Repository) StashList(ctx context.Context) ([]string, error) {
	output, err := r.run(ctx, "stash", "list")
	if err != nil {
		return nil, err
	}

	if output == "" {
		return []string{}, nil
	}

	return strings.Split(output, "\n"), nil
}

// StashDrop drops a stash
func (r *Repository) StashDrop(ctx context.Context, index int) error {
	_, err := r.run(ctx, "stash", "drop", fmt.Sprintf("stash@{%d}", index))
	return err
}

// Diff returns diff output
func (r *Repository) Diff(ctx context.Context, staged bool) (string, error) {
	args := []string{"diff", "--color=always"}
	if staged {
		args = append(args, "--staged")
	}
	return r.run(ctx, args...)
}

// DiffStat returns diff statistics
func (r *Repository) DiffStat(ctx context.Context, staged bool) (string, error) {
	args := []string{"diff", "--stat"}
	if staged {
		args = append(args, "--staged")
	}
	return r.run(ctx, args...)
}

// Reset resets changes
func (r *Repository) Reset(ctx context.Context, hard bool, ref string) error {
	args := []string{"reset"}
	if hard {
		args = append(args, "--hard")
	}
	if ref != "" {
		args = append(args, ref)
	}
	_, err := r.run(ctx, args...)
	return err
}

// ResetFile unstages a file
func (r *Repository) ResetFile(ctx context.Context, file string) error {
	_, err := r.run(ctx, "reset", "HEAD", "--", file)
	return err
}

// Remote returns the remote URL
func (r *Repository) Remote(ctx context.Context) string {
	url, _ := r.run(ctx, "remote", "get-url", "origin")
	return url
}

// LastCommit returns the last commit info
func (r *Repository) LastCommit(ctx context.Context) (*Commit, error) {
	commits, err := r.Log(ctx, 1)
	if err != nil {
		return nil, err
	}
	if len(commits) == 0 {
		return nil, fmt.Errorf("no commits")
	}
	return &commits[0], nil
}

// ============================================================
// Parser Functions
// ============================================================

// ParseStatus parses git status --porcelain=v2 --branch output
func ParseStatus(output string) *Status {
	lines := strings.Split(output, "\n")

	// Preallocate with a guess (e.g., number of lines)
	// Though number of modified files is usually much smaller than lines
	// But it avoids repeated appends.
	status := &Status{
		Staged:    make([]FileChange, 0, len(lines)),
		Modified:  make([]FileChange, 0, len(lines)),
		Untracked: make([]FileChange, 0, len(lines)),
		Deleted:   make([]FileChange, 0, len(lines)),
		IsClean:   true,
	}

	for _, line := range lines {
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "# ") {
			parseBranchHeader(line, status)
			continue
		}

		if strings.HasPrefix(line, "1 ") || strings.HasPrefix(line, "2 ") {
			parseFileEntry(line, status)
			continue
		}

		if strings.HasPrefix(line, "? ") {
			path := strings.TrimPrefix(line, "? ")
			status.Untracked = append(status.Untracked, FileChange{Path: path, Status: "?"})
			status.IsClean = false
			continue
		}

		if strings.HasPrefix(line, "u ") {
			status.HasConflicts = true
			status.IsClean = false
		}
	}

	return status
}

func parseBranchHeader(line string, status *Status) {
	if strings.HasPrefix(line, "# branch.head ") {
		status.Branch = strings.TrimPrefix(line, "# branch.head ")
		return
	}
	if strings.HasPrefix(line, "# branch.upstream ") {
		status.Remote = strings.TrimPrefix(line, "# branch.upstream ")
		return
	}
	if strings.HasPrefix(line, "# branch.ab ") {
		ab := strings.TrimPrefix(line, "# branch.ab ")
		parts := strings.Fields(ab)
		if len(parts) >= 2 {
			status.Ahead, _ = strconv.Atoi(strings.TrimPrefix(parts[0], "+"))
			status.Behind, _ = strconv.Atoi(strings.TrimPrefix(parts[1], "-"))
		}
	}
}

func parseFileEntry(line string, status *Status) {
	parts := strings.Fields(line)
	if len(parts) < 9 {
		return
	}

	xy := parts[1] // XY status
	path := parts[len(parts)-1]

	change := FileChange{Path: path, Status: xy}

	// Index status (staged)
	if xy[0] != '.' {
		status.Staged = append(status.Staged, change)
		status.IsClean = false
	}
	// Worktree status (modified)
	if xy[1] != '.' {
		status.Modified = append(status.Modified, change)
		status.IsClean = false
	}
}

// ParseLog parses git log output
func ParseLog(output string) []Commit {
	// Preallocate reasonable size? We don't know the count here easily without splitting.
	// But we can just use zero-length make.
	commits := make([]Commit, 0)

	if output == "" {
		return commits
	}

	lines := strings.Split(output, "\n")
	// If the user requested N commits, we could expect roughly N lines.
	// We could reallocate.
	if len(lines) > 0 {
		commits = make([]Commit, 0, len(lines))
	}

	for _, line := range lines {
		parts := strings.SplitN(line, "|", 6)
		if len(parts) == 6 {
			commits = append(commits, Commit{
				Hash:      parts[0],
				ShortHash: parts[1],
				Author:    parts[2],
				Email:     parts[3],
				Date:      parts[4],
				Message:   parts[5],
			})
		}
	}

	return commits
}

// ParseBranches parses git branch output
func ParseBranches(output string) []BranchInfo {
	lines := strings.Split(output, "\n")
	branches := make([]BranchInfo, 0, len(lines))

	for _, line := range lines {
		if line == "" {
			continue
		}

		branch := BranchInfo{}

		// Current branch
		if strings.HasPrefix(line, "* ") {
			branch.IsCurrent = true
			line = strings.TrimPrefix(line, "* ")
		} else {
			line = strings.TrimPrefix(line, "  ")
		}

		// Remote branch
		if strings.HasPrefix(line, "remotes/") {
			branch.IsRemote = true
			line = strings.TrimPrefix(line, "remotes/")
		}

		// Extract branch name (first field)
		parts := strings.Fields(line)
		if len(parts) > 0 {
			branch.Name = parts[0]
		}

		branches = append(branches, branch)
	}

	return branches
}
