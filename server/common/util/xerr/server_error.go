package xerr

import (
	"fmt"
)

// Server creates a server error with the given message
func Server(msg string) error {
	return wrapStack(&ServerErr{code: 0, msg: msg}, 1)
}

// ServerCode creates a server error with the given code and message
func ServerCode(code int, msg string) error {
	return wrapStack(&ServerErr{code: code, msg: msg}, 1)
}

// Serverf creates a server error, formats according to a format specifier
func Serverf(code int, format string, a ...interface{}) error {
	return wrapStack(&ServerErr{code: code, msg: fmt.Sprintf(format, a...)}, 1)
}

// ServerErr is a server error that carries a code and a message
type ServerErr struct {
	code int
	msg  string
}

func (e *ServerErr) CodeMessage() (int, string) {
	return e.code, e.msg
}

func (e *ServerErr) Error() string {
	return e.msg
}

func (e *ServerErr) ServerError() bool {
	return true
}

// IsServerError reports whether the error is a server error
func IsServerError(err error) bool {
	type serverErr interface {
		ServerError() bool
	}

	_, ok := Cause(err).(serverErr)
	return ok
}

func CheckServerErr(err error) (code int, msg string, is bool) {
	if err == nil {
		return 0, "", false
	}

	type serverErr interface {
		ServerError() bool
		CodeMessage() (int, string)
	}

	e, ok := Cause(err).(serverErr)
	if !ok {
		return 0, "", false
	}

	code, msg = e.CodeMessage()
	return code, msg, true
}
