package bizerrors

import (
	"fmt"
)

type bizError struct {
	code int
	err  error
	msg  string
}

func (e *bizError) Code() int {
	return e.code
}

func (e *bizError) Error() string {
	if e.msg != "" {
		return e.msg
	}
	if e.err != nil {
		return e.err.Error()
	}
	return ""
}

func (e *bizError) InnerError() error {
	return e.err
}

func New(code int, err error, msgs ...string) IBizError {
	msg := ""
	if len(msgs) > 0 {
		msg = msgs[0]
	}
	return &bizError{
		code: code,
		err:  err,
		msg:  msg,
	}
}

func Errorf(code int, format string, args ...interface{}) IBizError {
	return New(code, fmt.Errorf(format, args...))
}
