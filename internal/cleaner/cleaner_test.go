package cleaner

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Lucas-Damasceno-dev/repo-vacuum/internal/model"
)

func TestCleanDryRun(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "repo-clean-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	targetDir := filepath.Join(tmpDir, "my-app", "node_modules")
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(targetDir, "dummy.js")
	_ = os.WriteFile(f, make([]byte, 2048), 0644)

	entries := []model.ArtifactEntry{
		{
			Path:      targetDir,
			SizeBytes: 2048,
			Type:      model.TypeNodeModules,
		},
	}

	res := Clean(context.Background(), entries, true, 1)
	if res.TotalDeleted != 1 || res.BytesFreed != 2048 {
		t.Fatalf("unexpected dry-run stats: %+v", res)
	}

	// Verify dir was NOT deleted in dry-run
	if _, err := os.Stat(targetDir); os.IsNotExist(err) {
		t.Errorf("dry-run deleted target directory!")
	}
}

func TestCleanActual(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "repo-clean-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	targetDir := filepath.Join(tmpDir, "my-app", "target")
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(targetDir, "app.jar")
	_ = os.WriteFile(f, make([]byte, 4096), 0644)

	entries := []model.ArtifactEntry{
		{
			Path:      targetDir,
			SizeBytes: 4096,
			Type:      model.TypeTarget,
		},
	}

	res := Clean(context.Background(), entries, false, 1)
	if res.TotalDeleted != 1 || res.BytesFreed != 4096 {
		t.Fatalf("unexpected actual clean stats: %+v", res)
	}

	// Verify dir WAS deleted
	if _, err := os.Stat(targetDir); !os.IsNotExist(err) {
		t.Errorf("directory still exists after clean!")
	}
}
