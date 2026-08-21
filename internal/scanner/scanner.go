package scanner

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Lucas-Damasceno-dev/repo-vacuum/internal/model"
)

// ScanOptions configures the artifact scanner.
type ScanOptions struct {
	RootPath     string
	MaxDepth     int
	AllowedTypes []model.ArtifactType
	OlderThan    time.Duration
	Workers      int
}

// Scanner traverses paths and calculates artifact metrics.
type Scanner struct {
	opts ScanOptions
}

// New creates a new Scanner instance.
func New(opts ScanOptions) *Scanner {
	if opts.Workers <= 0 {
		opts.Workers = 8
	}
	if opts.MaxDepth <= 0 {
		opts.MaxDepth = 10
	}
	return &Scanner{opts: opts}
}

// Scan performs recursive discovery of disposable artifacts.
func (s *Scanner) Scan(ctx context.Context) ([]model.ArtifactEntry, error) {
	var candidates []string

	rootClean := filepath.Clean(s.opts.RootPath)
	rootDepth := strings.Count(rootClean, string(os.PathSeparator))

	err := filepath.WalkDir(rootClean, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // Skip unreadable directories
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if !d.IsDir() {
			return nil
		}

		if path == rootClean {
			return nil
		}

		// Don't walk inside .git
		if d.Name() == ".git" {
			return filepath.SkipDir
		}

		curDepth := strings.Count(path, string(os.PathSeparator)) - rootDepth
		if curDepth > s.opts.MaxDepth {
			return filepath.SkipDir
		}

		// Check if folder name is a known artifact
		if _, ok := model.KnownArtifactDirNames[d.Name()]; ok {
			candidates = append(candidates, path)
			return filepath.SkipDir // Do not recurse into artifact directories
		}

		return nil
	})

	if err != nil && err != context.Canceled {
		return nil, err
	}

	// Process size and metadata concurrently
	type jobResult struct {
		entry model.ArtifactEntry
		ok    bool
	}

	jobs := make(chan string, len(candidates))
	results := make(chan jobResult, len(candidates))

	var wg sync.WaitGroup
	for i := 0; i < s.opts.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range jobs {
				entry, ok := s.inspectArtifact(path)
				results <- jobResult{entry: entry, ok: ok}
			}
		}()
	}

	for _, c := range candidates {
		jobs <- c
	}
	close(jobs)

	wg.Wait()
	close(results)

	var entries []model.ArtifactEntry
	for res := range results {
		if res.ok {
			entries = append(entries, res.entry)
		}
	}

	return entries, nil
}

func (s *Scanner) inspectArtifact(path string) (model.ArtifactEntry, bool) {
	dirName := filepath.Base(path)
	artType, ok := model.KnownArtifactDirNames[dirName]
	if !ok {
		artType = model.TypeOther
	}

	if len(s.opts.AllowedTypes) > 0 {
		allowed := false
		for _, t := range s.opts.AllowedTypes {
			if t == artType {
				allowed = true
				break
			}
		}
		if !allowed {
			return model.ArtifactEntry{}, false
		}
	}

	size, lastMod, err := CalculateDirSize(path)
	if err != nil || size == 0 {
		return model.ArtifactEntry{}, false
	}

	if s.opts.OlderThan > 0 && time.Since(lastMod) < s.opts.OlderThan {
		return model.ArtifactEntry{}, false
	}

	parentDir := filepath.Dir(path)
	projectName := filepath.Base(parentDir)

	return model.ArtifactEntry{
		Path:         path,
		ProjectName:  projectName,
		ProjectPath:  parentDir,
		Type:         artType,
		SizeBytes:    size,
		LastModified: lastMod,
		Selected:     false,
		Deleted:      false,
	}, true
}

// CalculateDirSize returns the total byte size and newest modification time.
func CalculateDirSize(dirPath string) (int64, time.Time, error) {
	var totalSize int64
	var newestMod time.Time

	err := filepath.WalkDir(dirPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		if !d.IsDir() {
			totalSize += info.Size()
		}
		if info.ModTime().After(newestMod) {
			newestMod = info.ModTime()
		}
		return nil
	})

	return totalSize, newestMod, err
}
