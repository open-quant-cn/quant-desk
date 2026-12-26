package log

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/open-quant-cn/quant-desk/server/common/util/osutil"
	"github.com/open-quant-cn/quant-desk/server/common/util/runtimeutil"
	"github.com/open-quant-cn/quant-desk/server/common/util/sseutil"
	"github.com/open-quant-cn/quant-desk/server/common/util/xerr"
)

// NoticePanic records panic and returns the error for logging by caller
// The caller should log this error using their logging framework
func NoticePanic(ctx context.Context, names ...string) error {
	var name string
	if len(names) == 0 {
		name = runtimeutil.CallerFuncPos(1)
	} else {
		name = names[0]
	}
	if r := recover(); r != nil {
		var e error
		if err, ok := r.(error); ok {
			e = fmt.Errorf("[%s] %+v", name, err)
		} else if s, ok := r.(string); ok {
			e = xerr.New(s)
		} else {
			e = fmt.Errorf("%v", r)
		}
		// Return the error so caller can log it
		return e
	}
	return nil
}

// ReportError wraps the error with stack trace and context
// The caller should log this error using their logging framework
// Returns nil if err is nil or if it's a CustomError (business logic error)
func ReportError(ctx context.Context, err error, messages ...string) error {
	if err == nil {
		return nil
	}

	originErr := xerr.Cause(err)
	if originErr == nil {
		return nil
	}

	// Ignore business errors
	_, ok := originErr.(*xerr.CustomError)
	if ok {
		return nil
	}

	e := xerr.Wrap(err, messages...)

	// Caller should log this error with:
	Ctx(ctx).Errorf("%+v", e)

	return e
}

func JSONFormat(r any) string {
	// Marshal the result to JSON.
	response, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	return string(response)
}

func JSONIndentFormat(r any) string {
	// Marshal the result to JSON.
	response, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	return string(response)
}

func DebugPrint[T any](prefix string, r *T) {
	Debug(prefix, JSONIndentFormat(r))
}

func PrintStd[T any](r *T) {
	fmt.Println(JSONIndentFormat(r))
}

func DumpFile(dir, file string, T any) error {
	dir = osutil.FuzzDir(dir)
	if dir == "" {
		return fmt.Errorf("dir is empty")
	}

	data, err := json.MarshalIndent(T, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, file), data, 0o777)
}

func DumpFileSSE(dir, file string, ch chan any) error {
	dir = osutil.FuzzDir(dir)
	if dir == "" {
		return fmt.Errorf("dir is empty")
	}

	temp, err := os.Create(filepath.Join(dir, file))
	if err != nil {
		return err
	}

	defer func() {
		_ = temp.Close()
	}()

	for event := range ch {
		switch e := event.(type) {
		default:
			data, err := json.Marshal(event)
			if err != nil {
				panic(err)
			}

			_, _ = temp.WriteString("data: ")
			_, _ = temp.Write(data)
			_, _ = temp.WriteString("\n\n")
		case *sseutil.Event:
			data := e.Data
			if e.Type != "" {
				_, _ = fmt.Fprintf(temp, "%s: %s\n\n", e.Type, string(data))
			} else {
				_, _ = fmt.Fprintf(temp, "data: %s\n\n", string(data))
			}
		}
	}
	return nil
}
