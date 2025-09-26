package handlers

import "net/http"

type ServerError struct {
	StatusCode int
	Body       string
}

func NewServerError(err error) *ServerError {
	return &ServerError{
		StatusCode: http.StatusInternalServerError,
		Body:       err.Error(),
	}
}
