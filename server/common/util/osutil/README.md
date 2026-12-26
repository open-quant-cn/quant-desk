# OSUtil - Operating System Utilities

The `osutil` package provides a set of operating system helpers, mainly for file system path handling and directory lookup.

## Core features

### FuzzDir - Smart directory lookup

`FuzzDir` is the core of this package. It looks for a given directory or file across several possible relative path prefixes.

#### Basic usage

```go
package main

import (
    "fmt"
    "github.com/open-quant-cn/quant-desk/server/common/util/osutil"
)

func main() {
    // Look for the migrations directory
    path := osutil.FuzzDir("migrations")
    if path != "" {
        fmt.Printf("Found migrations at: %s\n", path)
    } else {
        fmt.Println("migrations not found")
    }
}
```

#### Default search paths

`FuzzDir` searches the following path prefixes by default:

- `./` - current directory
- `../` - parent directory
- `../../` - two levels up
- `../../../` - three levels up
- `../../../../` - four levels up

#### Use cases

```go
// Look for a configuration file in tests
configPath := osutil.FuzzDir("configs/app.yaml")

// Look for the migration file directory
migrationDir := osutil.FuzzDir("migrations")

// Look for a file in the project root
rootFile := osutil.FuzzDir("go.mod")
```

## Advanced configuration

### Custom search configuration

```go
// Build a custom configuration
config := osutil.DefaultFuzzerConfig().
    WithMaxDepth(2).                    // search at most 2 levels up
    WithCaseSensitive(false)            // case-insensitive matching

// Search with the custom configuration
path := osutil.FuzzDirWithConfig("Migrations", config)
```

### Configuration options

#### WithMaxDepth(depth int)

Sets the maximum search depth and generates the matching search prefixes:

```go
config := osutil.DefaultFuzzerConfig().WithMaxDepth(3)
// Generated search prefixes: ["./", "../", "../../", "../../../"]
```

#### WithSearchPrefixes(prefixes []string)

Custom search prefixes:

```go
config := osutil.DefaultFuzzerConfig().WithSearchPrefixes([]string{
    "./",
    "../config/",
    "../../shared/",
})
```

#### WithCaseSensitive(caseSensitive bool)

Controls whether matching is case sensitive:

```go
// Case-insensitive search, "migrations" also matches "Migrations"
config := osutil.DefaultFuzzerConfig().WithCaseSensitive(false)
```

## API reference

### Main functions

#### FuzzDir(relativePath string) string

Basic directory lookup that uses the default configuration.

**Parameters:**
- `relativePath`: the relative path to look for

**Returns:**
- The absolute path of the first match, or an empty string when nothing is found

#### FuzzDirWithConfig(relativePath string, config *FuzzerConfig) string

Directory lookup with a custom configuration.

#### FuzzDirAll(relativePath string) []string

Returns every matching path.

```go
// Look for every possible common directory
paths := osutil.FuzzDirAll("common")
for _, path := range paths {
    fmt.Printf("Found common at: %s\n", path)
}
```

#### FuzzDirAllWithConfig(relativePath string, config *FuzzerConfig) []string

Returns every matching path with a custom configuration.

### Helper functions

#### IsPathExists(path string) bool

Checks whether the path exists.

```go
if osutil.IsPathExists("/path/to/file") {
    // The path exists
}
```

#### IsDir(path string) bool

Checks whether the path is a directory.

```go
if osutil.IsDir("/path/to/directory") {
    // It is a directory
}
```

#### IsFile(path string) bool

Checks whether the path is a file.

```go
if osutil.IsFile("/path/to/file.txt") {
    // It is a file
}
```

#### GetWorkingDir() string

Returns the current working directory.

```go
wd := osutil.GetWorkingDir()
fmt.Printf("Current working directory: %s\n", wd)
```

#### RelativeToAbsolute(relativePath string) (string, error)

Converts a relative path to an absolute one.

```go
abs, err := osutil.RelativeToAbsolute("../config")
if err == nil {
    fmt.Printf("Absolute path: %s\n", abs)
}
```

#### GenerateSearchPrefixes(maxDepth int) []string

Generates the search prefixes for a maximum depth.

```go
prefixes := osutil.GenerateSearchPrefixes(3)
// Returns: ["./", "../", "../../", "../../../"]
```

## Practical examples

### 1. Look for a configuration file in tests

```go
func TestWithConfig(t *testing.T) {
    // Look for the test configuration file
    configPath := osutil.FuzzDir("testdata/config.yaml")
    require.NotEmpty(t, configPath, "config file not found")

    // Use the configuration file
    config, err := loadConfig(configPath)
    require.NoError(t, err)
}
```

### 2. Look for database migration files

```go
func setupDatabase() error {
    // Look for the migration file directory
    migrationDir := osutil.FuzzDir("migrations")
    if migrationDir == "" {
        return errors.New("migrations directory not found")
    }

    // Run the migrations
    return runMigrations(migrationDir)
}
```

### 3. Look for project resource files

```go
func loadTemplate() (*template.Template, error) {
    // Look for the template file
    templatePath := osutil.FuzzDir("templates/email.html")
    if templatePath == "" {
        return nil, errors.New("template not found")
    }

    return template.ParseFiles(templatePath)
}
```

### 4. Find the project root at different depths

```go
func findProjectRoot() string {
    // Look for the directory that contains go.mod
    return osutil.FuzzDir("go.mod")
}

func findGitRoot() string {
    // Look for the directory that contains .git
    return osutil.FuzzDir(".git")
}
```

### 5. Look for per-environment configuration files

```go
func loadEnvironmentConfig(env string) (string, error) {
    // Look for the environment specific configuration file
    envConfig := osutil.FuzzDir(fmt.Sprintf("configs/%s.yaml", env))
    if envConfig != "" {
        return envConfig, nil
    }

    // Fall back to the default configuration
    defaultConfig := osutil.FuzzDir("configs/default.yaml")
    if defaultConfig != "" {
        return defaultConfig, nil
    }

    return "", errors.New("no configuration file found")
}
```

## Performance

### Search strategy

- The function walks the search prefixes in order
- It returns as soon as it finds the first match (`FuzzDir`)
- It avoids unnecessary file system operations

### Tuning suggestions

1. **Limit the search depth**: set `MaxDepth` to what you actually need
2. **Custom prefixes**: use `WithSearchPrefixes` when the likely paths are known, to narrow the search
3. **Cache the result**: look up and cache frequently used paths at startup

```go
var (
    configPath string
    once       sync.Once
)

func getConfigPath() string {
    once.Do(func() {
        configPath = osutil.FuzzDir("configs/app.yaml")
    })
    return configPath
}
```

## Error handling

The functions are lenient: they return an empty string instead of an error when nothing is found:

```go
path := osutil.FuzzDir("nonexistent")
if path == "" {
    // Handle the not found case
    log.Warn("File not found, using default")
    path = "/default/path"
}
```

## Cross-platform compatibility

- The `filepath` package keeps path separators portable across platforms
- Windows, Linux and macOS are supported
- Path conventions of each platform are handled automatically

## Notes

1. **Permissions**: the program needs read access to the target directory
2. **Symlinks**: symlinks are followed
3. **Case**: matching is case sensitive by default and can be changed through the configuration
4. **Relative paths**: every search is relative to the current working directory

## Summary

`osutil.FuzzDir` gives Go projects flexible and powerful path lookup, which is especially useful for:

- Locating resource files in test environments
- Locating project configuration files dynamically
- Accessing resources across directories
- Keeping path handling simple

With sensible configuration and usage, file access in a project becomes more flexible and robust.
