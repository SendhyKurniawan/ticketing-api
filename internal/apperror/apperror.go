// Package apperror defines the single error shape every endpoint returns:
// {"error": {"code": "...", "message": "..."}}
package apperror

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Error struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Message }

func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

var (
	ErrNotFound       = New(http.StatusNotFound, "not_found", "resource not found")
	ErrNotImplemented = New(http.StatusNotImplemented, "not_implemented", "not implemented yet")
)

func BadRequest(message string) *Error {
	return New(http.StatusBadRequest, "bad_request", message)
}

// Respond writes err as JSON and aborts the request. Unknown errors become a
// generic 500 so database or internal details never reach the client.
func Respond(c *gin.Context, err error) {
	var e *Error
	if !errors.As(err, &e) {
		_ = c.Error(err) // picked up by the logger middleware
		e = New(http.StatusInternalServerError, "internal_error", "internal server error")
	}
	c.AbortWithStatusJSON(e.Status, gin.H{"error": e})
}
