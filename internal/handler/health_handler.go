package handler

import (
	"net/http"

	"github.com/Mihir2423/rssaggregator/pkg/response"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) HandlerReadiness(w http.ResponseWriter, r *http.Request) {
	response.RespondWithJSON(w, 200, struct{}{})
}
