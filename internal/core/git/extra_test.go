package git

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRepository_Stash_Integration(t *testing.T) {
	dir := createTestRepo(t)

	// Create initial commit
	createFile(t, dir, "file1.txt", "content1")
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-m", "Initial")

	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}

	// Modify file
	createFile(t, dir, "file1.txt", "modified content")

	// Stash
	err = repo.Stash("WIP change")
	if err != nil {
		t.Fatalf("Stash() error = %v", err)
	}

	// Verify working directory clean
	status, _ := repo.Status()
	if !status.IsClean {
		t.Error("After Stash, repo should be clean")
	}

	// List stashes
	stashes, err := repo.StashList()
	if err != nil {
		t.Fatalf("StashList() error = %v", err)
	}
	if len(stashes) != 1 {
		t.Errorf("StashList() count = %d, want 1", len(stashes))
	}

	// Pop stash
	err = repo.StashPop()
	if err != nil {
		t.Fatalf("StashPop() error = %v", err)
	}

	// Verify changes back
	content, _ := os.ReadFile(filepath.Join(dir, "file1.txt"))
	if string(content) != "modified content" {
		t.Errorf("File content = %q, want 'modified content'", string(content))
	}
}

func TestRepository_Reset_Integration(t *testing.T) {
	dir := createTestRepo(t)

	// Create commits
	createFile(t, dir, "file1.txt", "v1")
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-m", "v1")

	createFile(t, dir, "file1.txt", "v2")
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-m", "v2")

	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}

	// Soft reset (mixed) to previous commit
	// HEAD~1
	err = repo.Reset(false, "HEAD~1")
	if err != nil {
		t.Fatalf("Reset() error = %v", err)
	}

	// Check status: file1.txt should be modified (v2) but staged or unstaged depending on reset type.
	// Default reset is mixed, so unstaged.
	status, _ := repo.Status()
	if status.IsClean {
		t.Error("Repo should not be clean after reset")
	}
	// Verify current commit is v1
	log, _ := repo.Log(1)
	if log[0].Message != "v1" {
		t.Errorf("Head commit message = %q, want 'v1'", log[0].Message)
	}

	// Hard reset
	// First make change
	createFile(t, dir, "file1.txt", "garbage")
	err = repo.Reset(true, "HEAD") // Reset hard to HEAD (which is v1 now)
	if err != nil {
		t.Fatalf("Reset(hard) error = %v", err)
	}

	content, _ := os.ReadFile(filepath.Join(dir, "file1.txt"))
	if string(content) != "v1" {
		t.Errorf("File content = %q, want 'v1'", string(content))
	}
}

func TestRepository_ResetFile_Integration(t *testing.T) {
	dir := createTestRepo(t)

	// Create initial commit
	createFile(t, dir, "file1.txt", "v1")
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-m", "v1")

	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}

	// Modify and stage
	createFile(t, dir, "file1.txt", "v2")
	runGit(t, dir, "add", "file1.txt")

	status, _ := repo.Status()
	if len(status.Staged) != 1 {
		t.Fatal("File should be staged")
	}

	// Reset file (unstage)
	err = repo.ResetFile("file1.txt")
	if err != nil {
		t.Fatalf("ResetFile() error = %v", err)
	}

	status, _ = repo.Status()
	if len(status.Staged) != 0 {
		t.Error("Staged count should be 0")
	}
	if len(status.Modified) != 1 {
		t.Error("Modified count should be 1")
	}
}

func TestRepository_DeleteBranch_Integration(t *testing.T) {
	dir := createTestRepo(t)

	createFile(t, dir, "f.txt", "c")
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-m", "init")

	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}

	repo.CreateBranch("feature")

	branches, _ := repo.ListBranches()
	if len(branches) != 2 {
		t.Errorf("Branch count = %d, want 2", len(branches))
	}

	err = repo.DeleteBranch("feature", false)
	if err != nil {
		t.Fatalf("DeleteBranch() error = %v", err)
	}

	branches, _ = repo.ListBranches()
	if len(branches) != 1 {
		t.Errorf("Branch count = %d, want 1", len(branches))
	}
}

func TestRepository_Diff_Integration(t *testing.T) {
	dir := createTestRepo(t)
	createFile(t, dir, "f.txt", "v1\n")
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-m", "init")

	repo, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}

	createFile(t, dir, "f.txt", "v1\nv2\n")

	diff, err := repo.Diff(false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(diff, "v2") {
		t.Errorf("Diff should contain v2, got: %q", diff)
	}

	runGit(t, dir, "add", ".")
	diffStaged, err := repo.Diff(true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(diffStaged, "v2") {
		t.Errorf("Diff staged should contain v2, got: %q", diffStaged)
	}
}
