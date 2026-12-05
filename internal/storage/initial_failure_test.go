//go:build darwin || linux

package storage_test

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/mirzawho/example/internal/domain"
	"github.com/mirzawho/example/internal/storage"
)

// TestInitialWriteFailureLeavesNoDestination describes: Initial write failure leaves no destination
//
// A real failure while writing the initial snapshot leaves no incomplete destination file and a subsequent retry succeeds.
func TestInitialWriteFailureLeavesNoDestination(t *testing.T) {
	const modeEnv = "EXAMPLE_STORAGE_INITIAL_FAILURE_MODE"
	const pathEnv = "EXAMPLE_STORAGE_INITIAL_FAILURE_PATH"
	if os.Getenv(modeEnv) == "limit-write" {
		path := os.Getenv(pathEnv)
		if path == "" {
			t.Fatal("helper snapshot path is empty")
		}
		signal.Ignore(syscall.SIGXFSZ)
		var limit syscall.Rlimit
		if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
			t.Fatalf("read file-size resource limit: %v", err)
		}
		if limit.Max < 1 {
			t.Fatalf("hard file-size limit %d is below test limit", limit.Max)
		}
		limit.Cur = 1
		if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
			t.Fatalf("set file-size resource limit: %v", err)
		}

		if _, err := storage.Open(path); !errors.Is(err, syscall.EFBIG) {
			t.Fatalf("Open error = %v, want actual EFBIG from limited write", err)
		}
		return
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "snapshot.json")
	cmd := exec.Command(os.Args[0], "-test.run=^TestInitialWriteFailureLeavesNoDestination$")
	cmd.Env = append(os.Environ(), modeEnv+"=limit-write", pathEnv+"="+path)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("EFBIG helper process failed: %v\n%s", err, output)
	}

	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("destination after failed initial write: stat error = %v, want not-exist", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("list snapshot directory after failed initial write: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("directory contains artifacts after failed initial write: %v", entries)
	}

	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("retry Open after restoring normal file-size limit: %v", err)
	}
	got, err := store.Read()
	if err != nil {
		t.Fatalf("read snapshot from normal retry: %v", err)
	}
	want := domain.Snapshot{Tasks: []domain.Task{}, NextID: 1}
	assertSnapshotEqual(t, "snapshot after normal retry", got, want)
}
