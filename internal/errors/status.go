package app_errors

import "net/http"

type Code struct {
	Name       string
	HTTPStatus int
}

var (
	InternalServerErr = Code{
		Name:       "internal_server_error",
		HTTPStatus: http.StatusInternalServerError,
	}

	BadRequest = Code{
		Name:       "bad_request",
		HTTPStatus: http.StatusBadRequest,
	}

	Unauthorized = Code{
		Name:       "unauthorized",
		HTTPStatus: http.StatusUnauthorized,
	}

	Forbidden = Code{
		Name:       "forbidden",
		HTTPStatus: http.StatusForbidden,
	}

	NotFound = Code{
		Name:       "not_found",
		HTTPStatus: http.StatusNotFound,
	}

	Conflict = Code{
		Name:       "conflict",
		HTTPStatus: http.StatusConflict,
	}

	UnprocessableEntity = Code{
		Name:       "unprocessable_entity",
		HTTPStatus: http.StatusUnprocessableEntity,
	}

	TooManyRequests = Code{
		Name:       "too_many_requests",
		HTTPStatus: http.StatusTooManyRequests,
	}

	ServiceUnavailable = Code{
		Name:       "service_unavailable",
		HTTPStatus: http.StatusServiceUnavailable,
	}

	GatewayTimeout = Code{
		Name:       "gateway_timeout",
		HTTPStatus: http.StatusGatewayTimeout,
	}

	PayloadTooLarge = Code{
		Name:       "payload_too_large",
		HTTPStatus: http.StatusRequestEntityTooLarge,
	}
)
