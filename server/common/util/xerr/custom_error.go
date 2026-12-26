package xerr

import (
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// Custom biz custom error
func Custom(msg string) error {
	return wrapStack(&CustomError{code: 0, msg: msg}, 1)
}

// CustomCode biz custom error
func CustomCode(code int, msg string) error {
	return wrapStack(&CustomError{code: code, msg: msg}, 1)
}

// Customf biz custom error, formats according to a format specifier
func Customf(format string, a ...interface{}) error {
	return wrapStack(&CustomError{code: 0, msg: fmt.Sprintf(format, a...)}, 1)
}

// CustomError is a business error code and should not surface as a 500
type CustomError struct {
	code int
	msg  string
}

func (e *CustomError) CodeMessage() (int, string) {
	return e.code, e.msg
}

func (e *CustomError) Error() string {
	return e.msg
}

func (e *CustomError) CustomError() bool {
	return true
}

// IsCustomError reports whether the error is a business error
func IsCustomError(err error) bool {
	if err == nil {
		return false
	}

	type custom interface {
		CustomError() bool
		CodeMessage() (int, string)
	}

	_, ok := Cause(err).(custom)
	return ok
}

func CheckCustomErr(err error) (code int, msg string, is bool) {
	if err == nil {
		return 0, "", false
	}

	type custom interface {
		CustomError() bool
		CodeMessage() (int, string)
	}

	e, ok := Cause(err).(custom)
	if !ok {
		return 0, "", false
	}

	code, msg = e.CodeMessage()
	return code, msg, true
}

// IgnoreDuplicateEntryError ignore duplicate entry error,
// return nil if error message contain Duplicate entry,
// return err in other errors.
// The caller should log the ignored duplicate if needed
func IgnoreDuplicateEntryError(err error, msg ...interface{}) error {
	if IsUniqueError(err) {
		// Duplicate entry detected, return nil to ignore it
		// Caller can log if needed: log.Debugf("ignore duplicate record %v", msg)
		return nil
	}

	return wrapStack(err, 1)
}

// IsUniqueError reports whether the error is a SQL unique constraint violation
func IsUniqueError(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "Duplicate entry")
}

func IsNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	if strings.Contains(err.Error(), "not found") {
		return true
	}

	if errors.Is(err, gorm.ErrRecordNotFound) || strings.Contains(err.Error(), gorm.ErrRecordNotFound.Error()) {
		return true
	}

	return false
}
