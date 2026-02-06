package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Mihir2423/rssaggregator/internal/database"
	"github.com/Mihir2423/rssaggregator/internal/domain/models"
	"github.com/Mihir2423/rssaggregator/pkg/response"
	"github.com/google/uuid"
)

type FeedHandler struct {
	DB *database.Queries
}

func NewFeedHandler(db *database.Queries) *FeedHandler {
	return &FeedHandler{DB: db}
}

func (h *FeedHandler) HandlerCreateFeed(w http.ResponseWriter, r *http.Request, user database.User) {
	type parameters struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		response.RespondWithError(w, 400, fmt.Sprintf("Error parsing JSON: %v", err))
		return
	}

	feed, err := h.DB.CreateFeed(r.Context(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      params.Name,
		Url:       params.URL,
		UserID:    user.ID,
	})

	if err != nil {
		response.RespondWithError(w, 400, fmt.Sprintf("Couldn't create feed: %v", err))
		return
	}

	response.RespondWithJSON(w, 201, models.DatabaseFeedToFeed(feed))
}

func (h *FeedHandler) HandlerGetFeeds(w http.ResponseWriter, r *http.Request) {
	feeds, err := h.DB.GetFeeds(r.Context())

	if err != nil {
		response.RespondWithError(w, 400, fmt.Sprintf("Couldn't create feed: %v", err))
		return
	}

	response.RespondWithJSON(w, 201, models.DatabaseFeedsToFeeds(feeds))
}
