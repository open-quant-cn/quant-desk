package log

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
)

func TestCallerPrettySimple(t *testing.T) {
	// Create a buffer to capture log output
	var buf bytes.Buffer

	// Save original output
	originalOutput := logrus.StandardLogger().Out
	defer func() {
		logrus.SetOutput(originalOutput)
	}()

	// Set output to buffer
	logrus.SetOutput(&buf)

	// Enable caller reporting
	SetReportCaller(true)

	// Test with JSON formatter
	SetFormatterType("json")

	// Log a test message
	Info("Test message for caller info")

	// Parse the output
	var logEntry map[string]interface{}
	err := json.Unmarshal(buf.Bytes(), &logEntry)
	assert.NoError(t, err, "Should be able to parse JSON log")

	// Check that file path is simplified
	file, ok := logEntry["file"].(string)
	assert.True(t, ok, "File field should be present")
	assert.True(t, strings.Contains(file, "common/util/log/logrus_test.go"),
		"File path should contain simplified path, got: %s", file)
	assert.False(t, strings.Contains(file, "server/server"),
		"File path should not have duplicated project name")

	// Check that function name is simplified
	funcName, ok := logEntry["func"].(string)
	assert.True(t, ok, "Func field should be present")
	assert.Equal(t, "TestCallerPrettySimple", funcName,
		"Function name should be simplified to just the function name")
}

func TestCallerPrettySimpleNestedPath(t *testing.T) {
	// Create a buffer to capture log output
	var buf bytes.Buffer

	// Set output to buffer
	logrus.SetOutput(&buf)
	defer func() {
		logrus.SetOutput(originalLogger.Out)
	}()

	// Test path simplification for deeply nested paths
	testFunc := func() {
		Info("Nested function test")
	}

	testFunc()

	// Parse the output
	var logEntry map[string]interface{}
	err := json.Unmarshal(buf.Bytes(), &logEntry)
	assert.NoError(t, err)

	// Verify the path is properly simplified
	file, _ := logEntry["file"].(string)
	assert.True(t, strings.HasPrefix(file, "common/util/log/"),
		"Path should start with the path relative to the server directory")
}

var originalLogger = logrus.StandardLogger()

func TestFormatterTypes(t *testing.T) {
	tests := []struct {
		name     string
		format   string
		checkFor string
	}{
		{"JSON format", "json", `"level":"info"`},
		{"Text format", "text", "INFO"},
		{"Text with color", "text_color", "INFO"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			logrus.SetOutput(&buf)
			defer func() {
				logrus.SetOutput(originalLogger.Out)
			}()

			SetFormatterType(tt.format)
			Info("Test message")

			output := buf.String()
			assert.Contains(t, output, tt.checkFor,
				"Output should contain expected format marker")
		})
	}
}
