package osutil

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFuzzDir(t *testing.T) {
	// Create a temporary directory layout
	tmpDir := t.TempDir()

	// Create the directory layout
	testDirs := []string{
		"testdata",
		"configs",
		"migrations",
		"subdir/testdata",
		"level1/level2/configs",
	}

	for _, dir := range testDirs {
		fullPath := filepath.Join(tmpDir, dir)
		err := os.MkdirAll(fullPath, 0o755)
		require.NoError(t, err)
	}

	// Switch into a subdirectory of the test directory
	originalWD, err := os.Getwd()
	require.NoError(t, err)
	defer func() {
		err := os.Chdir(originalWD)
		require.NoError(t, err)
	}()

	// Switch to tmpDir/subdir for the test
	subDir := filepath.Join(tmpDir, "subdir")
	err = os.Chdir(subDir)
	require.NoError(t, err)

	tests := []struct {
		name         string
		relativePath string
		want         bool   // whether the path should be found
		contains     string // substring the returned path must contain
	}{
		{
			name:         "find current directory testdata",
			relativePath: "testdata",
			want:         true,
			contains:     "subdir/testdata",
		},
		{
			name:         "find parent directory configs",
			relativePath: "configs",
			want:         true,
			contains:     "configs",
		},
		{
			name:         "find parent directory migrations",
			relativePath: "migrations",
			want:         true,
			contains:     "migrations",
		},
		{
			name:         "find nested configs",
			relativePath: "level1/level2/configs",
			want:         true,
			contains:     "level1/level2/configs",
		},
		{
			name:         "not found directory",
			relativePath: "nonexistent",
			want:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FuzzDir(tt.relativePath)
			if tt.want {
				assert.NotEmpty(t, result, "expected to find directory")
				assert.Contains(t, result, tt.contains, "result should contain expected path")
				assert.True(t, IsDir(result), "result should be a directory")
			} else {
				assert.Empty(t, result, "expected not to find directory")
			}
		})
	}
}

func TestFuzzDirWithConfig(t *testing.T) {
	tmpDir := t.TempDir()

	// Create the test directory
	testDir := filepath.Join(tmpDir, "test")
	err := os.MkdirAll(testDir, 0o755)
	require.NoError(t, err)

	originalWD, err := os.Getwd()
	require.NoError(t, err)
	defer func() {
		err := os.Chdir(originalWD)
		require.NoError(t, err)
	}()

	err = os.Chdir(tmpDir)
	require.NoError(t, err)

	// Test a custom configuration
	config := &FuzzerConfig{
		SearchPrefixes: []string{"./", "../"},
		CaseSensitive:  true,
	}

	result := FuzzDirWithConfig("test", config)
	assert.NotEmpty(t, result)
	assert.Contains(t, result, "test")
}

func TestFuzzDirAll(t *testing.T) {
	tmpDir := t.TempDir()

	// Create several directories with the same name
	testDirs := []string{
		"common",
		"level1/common",
		"level1/level2/common",
	}

	for _, dir := range testDirs {
		fullPath := filepath.Join(tmpDir, dir)
		err := os.MkdirAll(fullPath, 0o755)
		require.NoError(t, err)
	}

	originalWD, err := os.Getwd()
	require.NoError(t, err)
	defer func() {
		err := os.Chdir(originalWD)
		require.NoError(t, err)
	}()

	// Switch into a deep directory
	deepDir := filepath.Join(tmpDir, "level1", "level2")
	err = os.Chdir(deepDir)
	require.NoError(t, err)

	results := FuzzDirAll("common")
	assert.NotEmpty(t, results, "should find at least one common directory")

	// The common directory of the current level should be found
	found := false
	for _, result := range results {
		if IsDir(result) {
			found = true
			break
		}
	}
	assert.True(t, found, "should find at least one valid directory")
}

func TestFuzzerConfig(t *testing.T) {
	t.Run("DefaultConfig", func(t *testing.T) {
		config := DefaultFuzzerConfig()
		assert.Equal(t, defaultSearchPrefixes, config.SearchPrefixes)
		assert.Equal(t, 5, config.MaxDepth)
		assert.True(t, config.CaseSensitive)
	})

	t.Run("WithMaxDepth", func(t *testing.T) {
		config := DefaultFuzzerConfig().WithMaxDepth(2)
		expected := []string{"./", "../", "../../"}
		assert.Equal(t, expected, config.SearchPrefixes)
		assert.Equal(t, 2, config.MaxDepth)
	})

	t.Run("WithSearchPrefixes", func(t *testing.T) {
		customPrefixes := []string{"./", "../custom/"}
		config := DefaultFuzzerConfig().WithSearchPrefixes(customPrefixes)
		assert.Equal(t, customPrefixes, config.SearchPrefixes)
	})

	t.Run("WithCaseSensitive", func(t *testing.T) {
		config := DefaultFuzzerConfig().WithCaseSensitive(false)
		assert.False(t, config.CaseSensitive)
	})
}

func TestGenerateSearchPrefixes(t *testing.T) {
	tests := []struct {
		name     string
		maxDepth int
		expected []string
	}{
		{
			name:     "depth 0",
			maxDepth: 0,
			expected: []string{"./"},
		},
		{
			name:     "depth 2",
			maxDepth: 2,
			expected: []string{"./", "../", "../../"},
		},
		{
			name:     "depth 3",
			maxDepth: 3,
			expected: []string{"./", "../", "../../", "../../../"},
		},
		{
			name:     "negative depth",
			maxDepth: -1,
			expected: []string{"./"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GenerateSearchPrefixes(tt.maxDepth)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsPathExists(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a test file
	testFile := filepath.Join(tmpDir, "test.txt")
	err := os.WriteFile(testFile, []byte("test"), 0o644)
	require.NoError(t, err)

	assert.True(t, IsPathExists(testFile))
	assert.True(t, IsPathExists(tmpDir))
	assert.False(t, IsPathExists(filepath.Join(tmpDir, "nonexistent")))
}

func TestIsDir(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a test file
	testFile := filepath.Join(tmpDir, "test.txt")
	err := os.WriteFile(testFile, []byte("test"), 0o644)
	require.NoError(t, err)

	assert.True(t, IsDir(tmpDir))
	assert.False(t, IsDir(testFile))
	assert.False(t, IsDir("/nonexistent"))
}

func TestIsFile(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a test file
	testFile := filepath.Join(tmpDir, "test.txt")
	err := os.WriteFile(testFile, []byte("test"), 0o644)
	require.NoError(t, err)

	assert.True(t, IsFile(testFile))
	assert.False(t, IsFile(tmpDir))
	assert.False(t, IsFile("/nonexistent"))
}

func TestGetWorkingDir(t *testing.T) {
	wd := GetWorkingDir()
	assert.NotEmpty(t, wd)

	// The returned path must be valid
	assert.True(t, IsDir(wd))
}

func TestRelativeToAbsolute(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{"current dir", "."},
		{"parent dir", ".."},
		{"relative path", "test/path"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			abs, err := RelativeToAbsolute(tt.path)
			assert.NoError(t, err)
			assert.True(t, filepath.IsAbs(abs))
		})
	}
}

func TestCaseInsensitiveFuzz(t *testing.T) {
	tmpDir := t.TempDir()

	// Create directories that differ only in case
	testDir := filepath.Join(tmpDir, "TestData")
	err := os.MkdirAll(testDir, 0o755)
	require.NoError(t, err)

	originalWD, err := os.Getwd()
	require.NoError(t, err)
	defer func() {
		err := os.Chdir(originalWD)
		require.NoError(t, err)
	}()

	err = os.Chdir(tmpDir)
	require.NoError(t, err)

	// Some file systems, such as APFS on macOS, are case-insensitive by default
	// so these tests focus on the case-insensitive lookup
	config := DefaultFuzzerConfig().WithCaseSensitive(false)
	result := FuzzDirWithConfig("testdata", config)
	assert.NotEmpty(t, result, "case insensitive should find TestData when looking for testdata")

	// The found path must keep the original directory casing
	assert.True(t, IsDir(result), "result should be a valid directory")

	// Strict case matching: build a scenario that only matches when case is ignored
	result2 := FuzzDirWithConfig("TESTDATA", config)
	assert.NotEmpty(t, result2, "case insensitive should find TestData when looking for TESTDATA")
}

func TestEmptyAndInvalidInputs(t *testing.T) {
	assert.Empty(t, FuzzDir(""))
	assert.Empty(t, FuzzDirAll(""))

	config := DefaultFuzzerConfig()
	assert.Empty(t, FuzzDirWithConfig("", config))
	assert.Empty(t, FuzzDirAllWithConfig("", config))
}

// BenchmarkFuzzDir measures the lookup cost
func BenchmarkFuzzDir(b *testing.B) {
	tmpDir := b.TempDir()

	// Create the test directory
	testDir := filepath.Join(tmpDir, "bench", "test")
	err := os.MkdirAll(testDir, 0o755)
	require.NoError(b, err)

	originalWD, err := os.Getwd()
	require.NoError(b, err)
	defer func() {
		err := os.Chdir(originalWD)
		require.NoError(b, err)
	}()

	err = os.Chdir(filepath.Join(tmpDir, "bench"))
	require.NoError(b, err)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		FuzzDir("test")
	}
}

// ExampleFuzzDir shows the basic usage
func ExampleFuzzDir() {
	// Assume this directory layout:
	// current/
	// ├── configs/
	// └── ../migrations/

	// Look for the migrations directory
	path := FuzzDir("migrations")
	if path != "" {
		// The full path of the migrations directory was found
		_ = path
	}
}

// ExampleFuzzDirWithConfig shows a custom configuration
func ExampleFuzzDirWithConfig() {
	// Custom config that only searches the current and parent directories
	config := DefaultFuzzerConfig().WithMaxDepth(1)

	path := FuzzDirWithConfig("configs", config)
	if path != "" {
		// The configs directory was found
		_ = path
	}
}
