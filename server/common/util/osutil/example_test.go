package osutil_test

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/open-quant-cn/quant-desk/server/common/util/osutil"
)

func ExampleFuzzDir() {
	// Assume this directory layout:
	// current/
	// ├── configs/
	// └── ../migrations/

	// Look for the migrations directory
	path := osutil.FuzzDir("migrations")
	if path != "" {
		fmt.Printf("Found migrations at: %s\n", path)
	} else {
		fmt.Println("migrations not found")
	}
}

func ExampleFuzzDirWithConfig() {
	// Custom config that only searches the current and parent directories
	config := osutil.DefaultFuzzerConfig().WithMaxDepth(1)

	path := osutil.FuzzDirWithConfig("configs", config)
	if path != "" {
		fmt.Printf("Found configs at: %s\n", path)
	}
}

func ExampleFuzzDirAll() {
	// Look for every common directory
	paths := osutil.FuzzDirAll("common")
	for i, path := range paths {
		fmt.Printf("Found common directory %d: %s\n", i+1, path)
	}
}

// Example_configurationFile locates a configuration file in the project
func Example_configurationFile() {
	// Look for the configuration file
	configPath := osutil.FuzzDir("configs/app.yaml")
	if configPath == "" {
		// Fall back to the default configuration
		configPath = osutil.FuzzDir("configs/default.yaml")
	}

	if configPath != "" {
		fmt.Printf("Using config file: %s\n", configPath)
		// Use the configuration file...
	} else {
		log.Fatal("No configuration file found")
	}
}

// Example_migrationDirectory locates the migration directory in tests
func Example_migrationDirectory() {
	// Look for the migration directory, which is common in tests
	migrationDir := osutil.FuzzDir("migrations")
	if migrationDir == "" {
		// Try other likely paths
		migrationDir = osutil.FuzzDir("model/migrations")
	}

	if migrationDir != "" {
		fmt.Printf("Found migration directory: %s\n", migrationDir)
		// Use the migration directory...
	}
}

// Example_projectRoot locates the project root
func Example_projectRoot() {
	// The go.mod file marks the project root
	goModPath := osutil.FuzzDir("go.mod")
	if goModPath != "" {
		projectRoot := filepath.Dir(goModPath)
		fmt.Printf("Project root: %s\n", projectRoot)
	}

	// The .git directory works as well
	gitPath := osutil.FuzzDir(".git")
	if gitPath != "" {
		gitRoot := filepath.Dir(gitPath)
		fmt.Printf("Git root: %s\n", gitRoot)
	}
}

// Example_multiEnvironment locates per-environment configuration files
func Example_multiEnvironment() {
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}

	// Look for the environment specific configuration file
	envConfig := osutil.FuzzDir(fmt.Sprintf("configs/%s.yaml", env))
	if envConfig != "" {
		fmt.Printf("Using %s config: %s\n", env, envConfig)
		return
	}

	// Fall back to the default configuration
	defaultConfig := osutil.FuzzDir("configs/default.yaml")
	if defaultConfig != "" {
		fmt.Printf("Using default config: %s\n", defaultConfig)
		return
	}

	log.Fatal("No configuration file found")
}

// Example_customSearchPaths uses custom search paths
func Example_customSearchPaths() {
	// Custom search paths, for example only a few known directories
	config := osutil.DefaultFuzzerConfig().WithSearchPrefixes([]string{
		"./configs/",
		"../shared/configs/",
		"../../global/configs/",
	})

	configPath := osutil.FuzzDirWithConfig("app.yaml", config)
	if configPath != "" {
		fmt.Printf("Found config in custom paths: %s\n", configPath)
	}
}

// Example_caseInsensitiveSearch searches without regard to case
func Example_caseInsensitiveSearch() {
	// Windows and some other setups need case-insensitive matching
	config := osutil.DefaultFuzzerConfig().WithCaseSensitive(false)

	// This finds "Migrations", "MIGRATIONS", "migrations" and so on
	migrationDir := osutil.FuzzDirWithConfig("migrations", config)
	if migrationDir != "" {
		fmt.Printf("Found migrations (case insensitive): %s\n", migrationDir)
	}
}

// Example_utilityFunctions uses the helper functions
func Example_utilityFunctions() {
	// Check whether the path exists
	if osutil.IsPathExists("/etc/hosts") {
		fmt.Println("/etc/hosts exists")
	}

	// Check whether it is a directory
	if osutil.IsDir("/tmp") {
		fmt.Println("/tmp is a directory")
	}

	// Check whether it is a file
	if osutil.IsFile("/etc/passwd") {
		fmt.Println("/etc/passwd is a file")
	}

	// Get the current working directory
	wd := osutil.GetWorkingDir()
	fmt.Printf("Current working directory: %s\n", wd)

	// Convert a relative path to an absolute one
	if abs, err := osutil.RelativeToAbsolute("../config"); err == nil {
		fmt.Printf("Absolute path: %s\n", abs)
	}
}
