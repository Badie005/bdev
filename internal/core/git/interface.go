package git

import "context"

// Repo defines the interface for git repository operations.
// This interface enables dependency injection and mocking in tests.
type Repo interface {
	// Status returns the current repository status
	Status(ctx context.Context) (*Status, error)

	// CurrentBranch returns the name of the current branch
	CurrentBranch(ctx context.Context) (string, error)

	// Log returns the commit history
	Log(ctx context.Context, count int) ([]Commit, error)

	// LogGraph returns commit history with ASCII graph
	LogGraph(ctx context.Context, count int) (string, error)

	// ListBranches returns all local and remote branches
	ListBranches(ctx context.Context) ([]BranchInfo, error)

	// Diff returns the diff output
	Diff(ctx context.Context, staged bool) (string, error)

	// DiffStat returns diff statistics
	DiffStat(ctx context.Context, staged bool) (string, error)

	// Remote returns the origin remote URL
	Remote(ctx context.Context) (string, error)

	// LastCommit returns the most recent commit
	LastCommit(ctx context.Context) (*Commit, error)

	// Add stages files for commit
	Add(ctx context.Context, files ...string) error

	// Commit creates a new commit with the given message
	Commit(ctx context.Context, message string, all bool) error

	// Push pushes commits to remote
	Push(ctx context.Context, force bool) error

	// Pull pulls changes from remote
	Pull(ctx context.Context) error

	// Fetch fetches from all remotes
	Fetch(ctx context.Context) error

	// CreateBranch creates a new branch
	CreateBranch(ctx context.Context, name string) error

	// SwitchBranch switches to an existing branch
	SwitchBranch(ctx context.Context, name string) error

	// CreateAndSwitch creates a new branch and switches to it
	CreateAndSwitch(ctx context.Context, name string) error

	// DeleteBranch deletes a branch
	DeleteBranch(ctx context.Context, name string, force bool) error

	// Stash stashes current changes
	Stash(ctx context.Context, message string) error

	// StashPop pops the latest stash
	StashPop(ctx context.Context) error

	// StashList lists all stashes
	StashList(ctx context.Context) ([]string, error)

	// StashDrop drops a stash by index
	StashDrop(ctx context.Context, index int) error

	// Reset resets changes
	Reset(ctx context.Context, hard bool, ref string) error

	// ResetFile unstages a specific file
	ResetFile(ctx context.Context, file string) error
}

// RepoOpener is a factory interface for opening repositories
type RepoOpener interface {
	Open(path string) (Repo, error)
	OpenCurrent() (Repo, error)
	IsRepo(path string) bool
}

// Ensure Repository implements Repo interface
var _ Repo = (*Repository)(nil)
