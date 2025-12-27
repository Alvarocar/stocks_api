package shared

import "net/http"

type StockError struct {
	Message string
	Code    int
}

func (e *StockError) Error() string {
	return e.Message
}

func (e *StockError) StatusCode() int {
	return e.Code
}

func NewNotFoundError(message string) *StockError {
	return &StockError{
		Message: message,
		Code:    http.StatusNotFound,
	}
}

func NewBadRequestError(message string) *StockError {
	return &StockError{
		Message: message,
		Code:    http.StatusBadRequest,
	}
}

func NewInternalServerError(message string) *StockError {
	return &StockError{
		Message: message,
		Code:    http.StatusInternalServerError,
	}
}

func ForbiddenError(message string) *StockError {
	return &StockError{
		Message: message,
		Code:    http.StatusForbidden,
	}
}
