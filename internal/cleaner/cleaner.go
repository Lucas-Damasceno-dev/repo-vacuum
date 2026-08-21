package cleaner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/Lucas-Damasceno-dev/repo-vacuum/internal/model"
)

// CleanResult reports statistics after deletion.
type CleanResult struct {
	TotalDeleted int64
	BytesFreed   int64
	Failed       int64
	Errors       []string
}

// Clean deletes the specified artifact directories safely.
func Clean(ctx context.Context, entries []model.ArtifactEntry, dryRun bool, workers int) CleanResult {
	if workers <= 0 {
		workers = 4
	}

	var res CleanResult
	var mu sync.Mutex
	jobs := make(chan model.ArtifactEntry, len(entries))

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for e := range jobs {
				select {
				case <-ctx.Done():
					return
				default:
				}

				if err := validateSafePath(e.Path); err != nil {
					atomic.AddInt64(&res.Failed, 1)
					mu.Lock()
					res.Errors = append(res.Errors, fmt.Sprintf("unsafe path %s: %v", e.Path, err))
					mu.Unlock()
					continue
				}

				if dryRun {
					atomic.AddInt64(&res.TotalDeleted, 1)
					atomic.AddInt64(&res.BytesFreed, e.SizeBytes)
					continue
				}

				err := os.RemoveAll(e.Path)
				if err != nil {
					atomic.AddInt64(&res.Failed, 1)
					mu.Lock()
					res.Errors = append(res.Errors, fmt.Sprintf("failed to remove %s: %v", e.Path, err))
					mu.Unlock()
				} else {
					atomic.AddInt64(&res.TotalDeleted, 1)
					atomic.AddInt64(&res.BytesFreed, e.SizeBytes)
				}
			}
		}()
	}

	for _, e := range entries {
		jobs <- e
	}
	close(jobs)

	wg.Wait()
	return res
}

func validateSafePath(path string) error {
	clean := filepath.Clean(path)
	if clean == "/" || clean == "." || clean == ".." {
		return fmt.Errorf("refusing to delete root/relative path: %s", clean)
	}

	home, _ := os.UserHomeDir()
	if clean == home {
		return fmt.Errorf("refusing to delete home directory: %s", clean)
	}

	base := filepath.Base(clean)
	if _, ok := model.KnownArtifactDirNames[base]; !ok {
		return fmt.Errorf("directory '%s' is not in the recognized artifact list", base)
	}

	// Must have a parent directory
	if !strings.Contains(clean, string(os.PathSeparator)) {
		return fmt.Errorf("path too shallow: %s", clean)
	}

	return nil
}
