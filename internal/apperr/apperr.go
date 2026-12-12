// Package apperr menyediakan error yang bisa dipetakan ke status HTTP oleh
// handler. Service dan repository tidak perlu tahu soal Gin.
package apperr

import "fmt"

type Kind int

const (
	KindValidation Kind = iota + 1
	KindUnauthorized
	KindForbidden
	KindNotFound
	KindConflict
)

type Field struct {
	Field   string
	Message string
}

type Error struct {
	Kind    Kind
	Message string
	Fields  []Field
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", kindName(e.Kind), e.Message)
}

func kindName(k Kind) string {
	switch k {
	case KindValidation:
		return "validasi"
	case KindUnauthorized:
		return "belum terautentikasi"
	case KindForbidden:
		return "dilarang"
	case KindNotFound:
		return "tidak ditemukan"
	case KindConflict:
		return "konflik"
	default:
		return "error"
	}
}

func Validation(message string, fields ...Field) *Error {
	return &Error{Kind: KindValidation, Message: message, Fields: fields}
}

func NotFound(message string) *Error {
	return &Error{Kind: KindNotFound, Message: message}
}

func Conflict(message string, fields ...Field) *Error {
	return &Error{Kind: KindConflict, Message: message, Fields: fields}
}

func Forbidden(message string) *Error {
	return &Error{Kind: KindForbidden, Message: message}
}

func Unauthorized(message string) *Error {
	return &Error{Kind: KindUnauthorized, Message: message}
}
