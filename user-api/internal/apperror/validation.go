package apperror

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

// New creates a public HTTP error with a custom status and message.
func New(status int, message string) *Error {
	return &Error{Status: status, Message: message}
}

// ValidationError converts a validator error into a readable 4xx error with
// field-specific, user-facing Chinese messages.
func ValidationError(err error) *Error {
	var verrs validator.ValidationErrors
	if errors.As(err, &verrs) {
		msgs := make([]string, 0, len(verrs))
		for _, fe := range verrs {
			if msg := fieldMessage(fe); msg != "" {
				msgs = append(msgs, msg)
			}
		}
		if len(msgs) > 0 {
			return New(http.StatusBadRequest, strings.Join(msgs, "；"))
		}
	}
	return ErrInvalidInput
}

// fieldMessage maps a validator field error to a friendly Chinese message.
// Keep this in sync with the validate tags declared in internal/types/types.go.
func fieldMessage(fe validator.FieldError) string {
	switch fe.Field() {
	case "Email":
		switch fe.Tag() {
		case "required":
			return "邮箱不能为空"
		case "email":
			return "邮箱格式不正确"
		}
	case "Password":
		switch fe.Tag() {
		case "required":
			return "密码不能为空"
		case "min":
			return "密码长度至少 6 位"
		}
	case "Name":
		if fe.Tag() == "required" {
			return "昵称不能为空"
		}
	}
	return ""
}
