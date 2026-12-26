package osutil

import (
	"os"
	"path/filepath"
	"strings"
)

// defaultSearchPrefixes are the path prefixes searched by default
var defaultSearchPrefixes = []string{
	"./",
	"../",
	"../../",
	"../../../",
	"../../../../",
	"../../../../../",
}

// FuzzerConfig configures the FuzzDir functions
type FuzzerConfig struct {
	// SearchPrefixes overrides the search prefixes, empty means the defaults
	SearchPrefixes []string
	// MaxDepth is the maximum number of parent levels, 4 by default (../../../../)
	MaxDepth int
	// CaseSensitive controls case matching, true by default
	CaseSensitive bool
}

// DefaultFuzzerConfig returns the default configuration
func DefaultFuzzerConfig() *FuzzerConfig {
	return &FuzzerConfig{
		SearchPrefixes: defaultSearchPrefixes,
		MaxDepth:       5,
		CaseSensitive:  true,
	}
}

// WithSearchPrefixes sets custom search prefixes
func (c *FuzzerConfig) WithSearchPrefixes(prefixes []string) *FuzzerConfig {
	c.SearchPrefixes = prefixes
	return c
}

// WithMaxDepth sets the maximum search depth
func (c *FuzzerConfig) WithMaxDepth(depth int) *FuzzerConfig {
	c.MaxDepth = depth
	// Generate the search prefixes from the depth
	prefixes := make([]string, depth+1)
	prefixes[0] = "./"
	for i := 1; i <= depth; i++ {
		prefixes[i] = strings.Repeat("../", i)
	}
	c.SearchPrefixes = prefixes
	return c
}

// WithCaseSensitive sets whether matching is case sensitive
func (c *FuzzerConfig) WithCaseSensitive(caseSensitive bool) *FuzzerConfig {
	c.CaseSensitive = caseSensitive
	return c
}

// FuzzDir looks up an existing path by its relative path and returns the absolute path
// relativePath: the path to look for, such as "migrations" or "config/app.yaml"
// It returns the first existing absolute path, or an empty string when nothing matches
func FuzzDir(relativePath string) string {
	return FuzzDirWithConfig(relativePath, DefaultFuzzerConfig())
}

// FuzzDirWithConfig looks up a path with a custom configuration
func FuzzDirWithConfig(relativePath string, config *FuzzerConfig) string {
	if relativePath == "" {
		return ""
	}

	// Clean the relative path
	relativePath = filepath.Clean(relativePath)

	// Walk the search prefixes
	for _, prefix := range config.SearchPrefixes {
		candidatePath := filepath.Join(prefix, relativePath)

		// Check whether the path exists
		if exists, absPath := checkPathExists(candidatePath, config.CaseSensitive); exists {
			return absPath
		}
	}

	return ""
}

// FuzzDirAll returns every matching path
func FuzzDirAll(relativePath string) []string {
	return FuzzDirAllWithConfig(relativePath, DefaultFuzzerConfig())
}

// FuzzDirAllWithConfig returns every matching path with a custom configuration
func FuzzDirAllWithConfig(relativePath string, config *FuzzerConfig) []string {
	if relativePath == "" {
		return nil
	}

	relativePath = filepath.Clean(relativePath)
	var results []string

	for _, prefix := range config.SearchPrefixes {
		candidatePath := filepath.Join(prefix, relativePath)

		if exists, absPath := checkPathExists(candidatePath, config.CaseSensitive); exists {
			results = append(results, absPath)
		}
	}

	return results
}

// checkPathExists reports whether the path exists and returns its absolute form
func checkPathExists(path string, caseSensitive bool) (bool, string) {
	// Try the exact path first
	if info, err := os.Stat(path); err == nil {
		if absPath, err := filepath.Abs(path); err == nil {
			// Only directories and regular files count
			if info.IsDir() || info.Mode().IsRegular() {
				return true, absPath
			}
		}
	}

	// Fall back to a fuzzy match when matching is case insensitive
	if !caseSensitive {
		if absPath := fuzzyPathMatch(path); absPath != "" {
			return true, absPath
		}
	}

	return false, ""
}

// fuzzyPathMatch performs a case-insensitive path match
func fuzzyPathMatch(targetPath string) string {
	dir := filepath.Dir(targetPath)
	base := filepath.Base(targetPath)

	// The parent directory must exist
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return ""
	}

	// Read the directory entries
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}

	// Compare without regard to case
	baseLower := strings.ToLower(base)
	for _, entry := range entries {
		if strings.ToLower(entry.Name()) == baseLower {
			candidatePath := filepath.Join(dir, entry.Name())
			if absPath, err := filepath.Abs(candidatePath); err == nil {
				return absPath
			}
		}
	}

	return ""
}

// GenerateSearchPrefixes builds the search prefixes for a maximum depth
func GenerateSearchPrefixes(maxDepth int) []string {
	if maxDepth < 0 {
		maxDepth = 0
	}

	prefixes := make([]string, maxDepth+1)
	prefixes[0] = "./"

	for i := 1; i <= maxDepth; i++ {
		prefixes[i] = strings.Repeat("../", i)
	}

	return prefixes
}

// IsPathExists reports whether the path exists
func IsPathExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

// IsDir reports whether the path is a directory
func IsDir(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// IsFile reports whether the path is a regular file
func IsFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.Mode().IsRegular()
}

// GetWorkingDir returns the current working directory
func GetWorkingDir() string {
	wd, err := os.Getwd()
	if err != nil {
		return ""
	}
	return wd
}

// RelativeToAbsolute converts a relative path to an absolute one
func RelativeToAbsolute(relativePath string) (string, error) {
	return filepath.Abs(relativePath)
}
