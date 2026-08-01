package app_errors

import (
	"errors"
	"net/http"
)

type AppError struct {
	Code    Code
	Message string
	Err     error
}

func (e *AppError) Error() string {
	return e.Err.Error()
}

func (e *AppError) GetMessage() string {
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

func FromError(err error) AppError {
	var (
		appErr      *AppError
		maxBytesErr *http.MaxBytesError
	)

	switch {
	case errors.As(err, &maxBytesErr):
		err = NewError(
			PayloadTooLarge,
			"request body exceeds the maximum allowed size",
			err,
		)
	}

	if !errors.As(err, &appErr) {
		return AppError{
			Code:    InternalServerErr,
			Message: "internal server error",
			Err:     err,
		}
	}

	return *appErr
}

func NewError(code Code, message string, err error) error {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}
