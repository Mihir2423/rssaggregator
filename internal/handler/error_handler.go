package handler

import (
	"net/http"

	"github.com/Mihir2423/rssaggregator/pkg/response"
)

type ErrorHandler struct{}

func NewErrorHandler() *ErrorHandler {
	return &ErrorHandler{}
}

func (h *ErrorHandler) HandleErr(w http.ResponseWriter, r *http.Request) {
	response.RespondWithError(w, 400, "Something went wrong")
}
