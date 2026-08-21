package scanner

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Lucas-Damasceno-dev/repo-vacuum/internal/model"
)

func TestScannerFindsArtifacts(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "repo-vacuum-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create simulated projects
	nodeProj := filepath.Join(tmpDir, "node-project", "node_modules", "some-pkg")
	if err := os.MkdirAll(nodeProj, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nodeProj, "index.js"), []byte("console.log('hello')"), 0644); err != nil {
		t.Fatal(err)
	}

	rustProj := filepath.Join(tmpDir, "rust-project", "target", "debug")
	if err := os.MkdirAll(rustProj, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rustProj, "binary"), make([]byte, 1024), 0755); err != nil {
		t.Fatal(err)
	}

	s := New(ScanOptions{
		RootPath: tmpDir,
		Workers:  2,
	})

	entries, err := s.Scan(context.Background())
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}

	if len(entries) != 2 {
		t.Fatalf("expected 2 artifacts, found %d", len(entries))
	}

	foundNode := false
	foundRust := false
	for _, e := range entries {
		if e.Type == model.TypeNodeModules && e.ProjectName == "node-project" {
			foundNode = true
		}
		if e.Type == model.TypeTarget && e.ProjectName == "rust-project" {
			foundRust = true
		}
	}

	if !foundNode || !foundRust {
		t.Errorf("did not find expected artifacts: node=%v, rust=%v", foundNode, foundRust)
	}
}

func TestCalculateDirSize(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "repo-size-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	f1 := filepath.Join(tmpDir, "file1.bin")
	f2 := filepath.Join(tmpDir, "sub", "file2.bin")
	_ = os.MkdirAll(filepath.Dir(f2), 0755)

	_ = os.WriteFile(f1, make([]byte, 500), 0644)
	_ = os.WriteFile(f2, make([]byte, 500), 0644)

	size, _, err := CalculateDirSize(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	if size != 1000 {
		t.Errorf("expected size 1000, got %d", size)
	}
}
