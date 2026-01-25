package git

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRepository_Stash_Integration(t *testing.T) {
	dir := createTestRepo(t)

	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}

	// Initial commit
	createFile(t, dir, "init", "init")
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-m", "init")

	// Create a file and stash it
	createFile(t, dir, "stash_me.txt", "stash content")
	runGit(t, dir, "add", ".")

	// Test Stash
	err = repo.Stash("my stash")
	if err != nil {
		t.Fatalf("Stash() error = %v", err)
	}

	// Verify stash list
	stashes, err := repo.StashList()
	if err != nil {
		t.Fatalf("StashList() error = %v", err)
	}
	if len(stashes) != 1 {
		t.Errorf("StashList count = %d, want 1", len(stashes))
	}
	if !strings.Contains(stashes[0], "my stash") {
		t.Errorf("Stash message not found: %s", stashes[0])
	}

	// Test StashPop
	err = repo.StashPop()
	if err != nil {
		t.Fatalf("StashPop() error = %v", err)
	}

	// File should exist again
	if _, err := os.Stat(filepath.Join(dir, "stash_me.txt")); os.IsNotExist(err) {
		t.Error("File should be restored after pop")
	}

	// Test StashDrop
	createFile(t, dir, "stash_me_2.txt", "content")
	runGit(t, dir, "add", ".")
	repo.Stash("stash 2")

	err = repo.StashDrop(0)
	if err != nil {
		t.Fatalf("StashDrop() error = %v", err)
	}

	stashes, _ = repo.StashList()
	if len(stashes) != 0 {
		t.Errorf("StashList count after drop = %d, want 0", len(stashes))
	}
}

func TestRepository_Reset_Integration(t *testing.T) {
	dir := createTestRepo(t)
	repo, _ := Open(dir)

	// Create initial commit
	createFile(t, dir, "reset.txt", "initial")
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-m", "initial")

	// Modify file
	createFile(t, dir, "reset.txt", "modified")
	runGit(t, dir, "add", ".")

	// Test Reset (hard=true)
	err := repo.Reset(true, "HEAD")
	if err != nil {
		t.Fatalf("Reset(hard) error = %v", err)
	}

	// File content should be back to initial
	content, _ := os.ReadFile(filepath.Join(dir, "reset.txt"))
	if string(content) != "initial" {
		t.Errorf("File content = %q, want 'initial'", string(content))
	}

	// Test ResetFile
	createFile(t, dir, "reset.txt", "modified2")
	runGit(t, dir, "add", ".")

	err = repo.ResetFile("reset.txt")
	if err != nil {
		t.Fatalf("ResetFile() error = %v", err)
	}

	// Should be unstaged but modified
	status, _ := repo.Status()
	if len(status.Staged) != 0 {
		t.Error("Staged count should be 0")
	}
	if len(status.Modified) != 1 {
		t.Error("Modified count should be 1")
	}
}
