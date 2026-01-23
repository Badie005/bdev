package git

import "context"

// MockRepository is a test mock implementation of the Repo interface
type MockRepository struct {
	// Configurable return values
	StatusFunc          func(ctx context.Context) (*Status, error)
	CurrentBranchFunc   func() string
	LogFunc             func(ctx context.Context, count int) ([]Commit, error)
	LogGraphFunc        func(ctx context.Context, count int) (string, error)
	ListBranchesFunc    func(ctx context.Context) ([]BranchInfo, error)
	DiffFunc            func(ctx context.Context, staged bool) (string, error)
	DiffStatFunc        func(ctx context.Context, staged bool) (string, error)
	RemoteFunc          func(ctx context.Context) (string, error)
	LastCommitFunc      func(ctx context.Context) (*Commit, error)
	AddFunc             func(ctx context.Context, files ...string) error
	CommitFunc          func(ctx context.Context, message string, all bool) error
	PushFunc            func(ctx context.Context, force bool) error
	PullFunc            func(ctx context.Context) error
	FetchFunc           func(ctx context.Context) error
	CreateBranchFunc    func(ctx context.Context, name string) error
	SwitchBranchFunc    func(ctx context.Context, name string) error
	CreateAndSwitchFunc func(ctx context.Context, name string) error
	DeleteBranchFunc    func(ctx context.Context, name string, force bool) error
	StashFunc           func(ctx context.Context, message string) error
	StashPopFunc        func(ctx context.Context) error
	StashListFunc       func(ctx context.Context) ([]string, error)
	StashDropFunc       func(ctx context.Context, index int) error
	ResetFunc           func(ctx context.Context, hard bool, ref string) error
	ResetFileFunc       func(ctx context.Context, file string) error

	// Call tracking
	Calls []string
}

// Ensure MockRepository implements Repo interface
var _ Repo = (*MockRepository)(nil)

// Status calls the mock StatusFunc.
func (m *MockRepository) Status(ctx context.Context) (*Status, error) {
	m.Calls = append(m.Calls, "Status")
	if m.StatusFunc != nil {
		return m.StatusFunc(ctx)
	}
	return &Status{IsClean: true, Branch: "main"}, nil
}

// CurrentBranch calls the mock CurrentBranchFunc.
func (m *MockRepository) CurrentBranch() string {
	m.Calls = append(m.Calls, "CurrentBranch")
	if m.CurrentBranchFunc != nil {
		return m.CurrentBranchFunc()
	}
	return "main"
}

// Log calls the mock LogFunc.
func (m *MockRepository) Log(ctx context.Context, count int) ([]Commit, error) {
	m.Calls = append(m.Calls, "Log")
	if m.LogFunc != nil {
		return m.LogFunc(ctx, count)
	}
	return []Commit{}, nil
}

// LogGraph calls the mock LogGraphFunc.
func (m *MockRepository) LogGraph(ctx context.Context, count int) (string, error) {
	m.Calls = append(m.Calls, "LogGraph")
	if m.LogGraphFunc != nil {
		return m.LogGraphFunc(ctx, count)
	}
	return "", nil
}

// ListBranches calls the mock ListBranchesFunc.
func (m *MockRepository) ListBranches(ctx context.Context) ([]BranchInfo, error) {
	m.Calls = append(m.Calls, "ListBranches")
	if m.ListBranchesFunc != nil {
		return m.ListBranchesFunc(ctx)
	}
	return []BranchInfo{{Name: "main", IsCurrent: true}}, nil
}

// Diff calls the mock DiffFunc.
func (m *MockRepository) Diff(ctx context.Context, staged bool) (string, error) {
	m.Calls = append(m.Calls, "Diff")
	if m.DiffFunc != nil {
		return m.DiffFunc(ctx, staged)
	}
	return "", nil
}

// DiffStat calls the mock DiffStatFunc.
func (m *MockRepository) DiffStat(ctx context.Context, staged bool) (string, error) {
	m.Calls = append(m.Calls, "DiffStat")
	if m.DiffStatFunc != nil {
		return m.DiffStatFunc(ctx, staged)
	}
	return "", nil
}

// Remote calls the mock RemoteFunc.
func (m *MockRepository) Remote(ctx context.Context) (string, error) {
	m.Calls = append(m.Calls, "Remote")
	if m.RemoteFunc != nil {
		return m.RemoteFunc(ctx)
	}
	return "https://github.com/test/repo.git", nil
}

// LastCommit calls the mock LastCommitFunc.
func (m *MockRepository) LastCommit(ctx context.Context) (*Commit, error) {
	m.Calls = append(m.Calls, "LastCommit")
	if m.LastCommitFunc != nil {
		return m.LastCommitFunc(ctx)
	}
	return &Commit{Hash: "abc123", Message: "test commit"}, nil
}

// Add calls the mock AddFunc.
func (m *MockRepository) Add(ctx context.Context, files ...string) error {
	m.Calls = append(m.Calls, "Add")
	if m.AddFunc != nil {
		return m.AddFunc(ctx, files...)
	}
	return nil
}

// Commit calls the mock CommitFunc.
func (m *MockRepository) Commit(ctx context.Context, message string, all bool) error {
	m.Calls = append(m.Calls, "Commit")
	if m.CommitFunc != nil {
		return m.CommitFunc(ctx, message, all)
	}
	return nil
}

// Push calls the mock PushFunc.
func (m *MockRepository) Push(ctx context.Context, force bool) error {
	m.Calls = append(m.Calls, "Push")
	if m.PushFunc != nil {
		return m.PushFunc(ctx, force)
	}
	return nil
}

// Pull calls the mock PullFunc.
func (m *MockRepository) Pull(ctx context.Context) error {
	m.Calls = append(m.Calls, "Pull")
	if m.PullFunc != nil {
		return m.PullFunc(ctx)
	}
	return nil
}

// Fetch calls the mock FetchFunc.
func (m *MockRepository) Fetch(ctx context.Context) error {
	m.Calls = append(m.Calls, "Fetch")
	if m.FetchFunc != nil {
		return m.FetchFunc(ctx)
	}
	return nil
}

// CreateBranch calls the mock CreateBranchFunc.
func (m *MockRepository) CreateBranch(ctx context.Context, name string) error {
	m.Calls = append(m.Calls, "CreateBranch")
	if m.CreateBranchFunc != nil {
		return m.CreateBranchFunc(ctx, name)
	}
	return nil
}

// SwitchBranch calls the mock SwitchBranchFunc.
func (m *MockRepository) SwitchBranch(ctx context.Context, name string) error {
	m.Calls = append(m.Calls, "SwitchBranch")
	if m.SwitchBranchFunc != nil {
		return m.SwitchBranchFunc(ctx, name)
	}
	return nil
}

// CreateAndSwitch calls the mock CreateAndSwitchFunc.
func (m *MockRepository) CreateAndSwitch(ctx context.Context, name string) error {
	m.Calls = append(m.Calls, "CreateAndSwitch")
	if m.CreateAndSwitchFunc != nil {
		return m.CreateAndSwitchFunc(ctx, name)
	}
	return nil
}

// DeleteBranch calls the mock DeleteBranchFunc.
func (m *MockRepository) DeleteBranch(ctx context.Context, name string, force bool) error {
	m.Calls = append(m.Calls, "DeleteBranch")
	if m.DeleteBranchFunc != nil {
		return m.DeleteBranchFunc(ctx, name, force)
	}
	return nil
}

// Stash calls the mock StashFunc.
func (m *MockRepository) Stash(ctx context.Context, message string) error {
	m.Calls = append(m.Calls, "Stash")
	if m.StashFunc != nil {
		return m.StashFunc(ctx, message)
	}
	return nil
}

// StashPop calls the mock StashPopFunc.
func (m *MockRepository) StashPop(ctx context.Context) error {
	m.Calls = append(m.Calls, "StashPop")
	if m.StashPopFunc != nil {
		return m.StashPopFunc(ctx)
	}
	return nil
}

// StashList calls the mock StashListFunc.
func (m *MockRepository) StashList(ctx context.Context) ([]string, error) {
	m.Calls = append(m.Calls, "StashList")
	if m.StashListFunc != nil {
		return m.StashListFunc(ctx)
	}
	return []string{}, nil
}

// StashDrop calls the mock StashDropFunc.
func (m *MockRepository) StashDrop(ctx context.Context, index int) error {
	m.Calls = append(m.Calls, "StashDrop")
	if m.StashDropFunc != nil {
		return m.StashDropFunc(ctx, index)
	}
	return nil
}

// Reset calls the mock ResetFunc.
func (m *MockRepository) Reset(ctx context.Context, hard bool, ref string) error {
	m.Calls = append(m.Calls, "Reset")
	if m.ResetFunc != nil {
		return m.ResetFunc(ctx, hard, ref)
	}
	return nil
}

// ResetFile calls the mock ResetFileFunc.
func (m *MockRepository) ResetFile(ctx context.Context, file string) error {
	m.Calls = append(m.Calls, "ResetFile")
	if m.ResetFileFunc != nil {
		return m.ResetFileFunc(ctx, file)
	}
	return nil
}
