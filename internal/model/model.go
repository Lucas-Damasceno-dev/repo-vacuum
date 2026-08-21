package model

import (
	"fmt"
	"time"
)

// ArtifactType represents a category of disposable build/cache directory.
type ArtifactType string

const (
	TypeNodeModules ArtifactType = "node_modules"
	TypeTarget      ArtifactType = "target"
	TypeVenv        ArtifactType = "venv"
	TypeBuildDist   ArtifactType = "dist/build"
	TypePyCache     ArtifactType = "pycache"
	TypeGradle      ArtifactType = "gradle"
	TypeOther       ArtifactType = "other"
)

// ArtifactEntry represents a found artifact on disk.
type ArtifactEntry struct {
	Path         string
	ProjectName  string
	ProjectPath  string
	Type         ArtifactType
	SizeBytes    int64
	LastModified time.Time
	Selected     bool
	Deleted      bool
	Error        error
}

// HumanSize formats bytes into readable human units (KB, MB, GB).
func HumanSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// KnownArtifactDirNames maps folder names to their artifact type.
var KnownArtifactDirNames = map[string]ArtifactType{
	"node_modules":    TypeNodeModules,
	"target":          TypeTarget,
	".venv":           TypeVenv,
	"venv":            TypeVenv,
	".pytest_cache":   TypePyCache,
	"__pycache__":     TypePyCache,
	".mypy_cache":     TypePyCache,
	".ruff_cache":     TypePyCache,
	"dist":            TypeBuildDist,
	"build":           TypeBuildDist,
	".next":           TypeBuildDist,
	".turbo":          TypeBuildDist,
	".nuxt":           TypeBuildDist,
	".output":         TypeBuildDist,
	".gradle":         TypeGradle,
}
