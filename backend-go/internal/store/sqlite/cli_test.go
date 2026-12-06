package sqlite

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestRunDBSnapshotAndCheckCLI(t *testing.T) {
	dir := t.TempDir()
	srcPath := filepath.Join(dir, "source.db")
	snapPath := filepath.Join(dir, "snapshot.db")

	store, err := OpenStore(context.Background(), StoreConfig{
		Path:        srcPath,
		BusyTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("OpenStore() error = %v", err)
	}
	defer store.Close()
	if err := EnsureCompatibleSchema(context.Background(), store, true); err != nil {
		t.Fatalf("EnsureCompatibleSchema() error = %v", err)
	}

	var stderr bytes.Buffer
	if code := RunDBSnapshotCLI([]string{"-source", srcPath, "-destination", snapPath}, &stderr); code != 0 {
		t.Fatalf("RunDBSnapshotCLI() = %d, stderr = %s", code, stderr.String())
	}

	var stdout bytes.Buffer
	stderr.Reset()
	if code := RunDBCheckCLI([]string{"-db", snapPath}, &stdout, &stderr); code != 0 {
		t.Fatalf("RunDBCheckCLI() = %d, stdout = %s, stderr = %s", code, stdout.String(), stderr.String())
	}
}
