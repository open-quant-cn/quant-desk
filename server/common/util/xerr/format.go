package xerr

import (
	"fmt"
	"strings"
)

const (
	// Maximum number of stack frames to include in error_detail
	maxStackFrames = 5
	// Project path marker to identify project files
	projectMarker = "server/"
)

// SimplifyStackTrace parses the formatted stack trace and extracts only project files
// Returns a simplified array of "file:line" strings
func SimplifyStackTrace(formatted string) []string {
	lines := strings.Split(formatted, "\n")
	var result []string

	for i := 0; i < len(lines) && len(result) < maxStackFrames; i++ {
		line := strings.TrimSpace(lines[i])

		// Look for lines that contain file paths (they start with a tab)
		if strings.HasPrefix(lines[i], "\t") && strings.Contains(line, ".go:") {
			// Extract the file path
			filePath := strings.TrimSpace(line)

			// Only include project files (skip third-party libraries)
			if idx := strings.LastIndex(filePath, projectMarker); idx != -1 {
				// Extract the relative path after projectMarker
				relativePath := filePath[idx+len(projectMarker):]

				// Further simplify by removing everything before the first directory
				// For example: common/util/xerr/errors.go:114
				result = append(result, relativePath)
			}
		}
	}

	return result
}

// GetStackTrace attempts to extract a simplified stack trace from the given error.
// Returns nil if no stack trace is found.
func GetStackTrace(err error) []string {
	if err == nil {
		return nil
	}

	// Try to format with %+v to get detailed error with stack
	if fmtErr, ok := err.(fmt.Formatter); ok {
		formatted := fmt.Sprintf("%+v", fmtErr)
		// Only add if it contains stack trace information (multiple lines)
		if strings.Contains(formatted, "\n") && strings.Contains(formatted, ".go:") {
			// Parse and simplify the stack trace
			simplifiedStack := SimplifyStackTrace(formatted)
			if len(simplifiedStack) > 0 {
				return simplifiedStack
			}
		}
	}

	return nil
}
