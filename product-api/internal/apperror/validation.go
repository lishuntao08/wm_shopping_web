package apperror

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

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
			return "名称不能为空"
		}
	case "Slug":
		if fe.Tag() == "required" {
			return "Slug 不能为空"
		}
	}
	return ""
}
