package log

import (
	"github.com/davecgh/go-spew/spew"
)

func SpewDump(a ...interface{}) {
	spew.Dump(a...)
}
