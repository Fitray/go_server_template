package app_errors

import "net/http"

type AppError struct {
	Code    Code
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Message == "" && e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func (e *AppError) GetStatusCode() int {
	if e.Code.HTTPStatus == 0 {
		return http.StatusInternalServerError
	}
	return e.Code.HTTPStatus
}

func (e *AppError) GetCodeName() string {
	return e.Code.Name
}

func NewError(code Code, message string, err error) error {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}
