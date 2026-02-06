package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Mihir2423/rssaggregator/internal/database"
	"github.com/Mihir2423/rssaggregator/internal/domain/models"
	"github.com/Mihir2423/rssaggregator/pkg/response"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type FeedFollowHandler struct {
	DB *database.Queries
}

func NewFeedFollowHandler(db *database.Queries) *FeedFollowHandler {
	return &FeedFollowHandler{DB: db}
}

func (h *FeedFollowHandler) HandlerCreateFeedFeedFollow(w http.ResponseWriter, r *http.Request, user database.User) {
	type parameters struct {
		FeedID uuid.UUID `json:"feed_id"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		response.RespondWithError(w, 400, fmt.Sprintf("Error parsing JSON: %v", err))
		return
	}

	feed, err := h.DB.CreateFeedFollow(r.Context(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		FeedID:    params.FeedID,
		UserID:    user.ID,
	})

	if err != nil {
		response.RespondWithError(w, 400, fmt.Sprintf("Couldn't create feed follow: %v", err))
		return
	}

	response.RespondWithJSON(w, 201, models.DatabaseFeedFollowToFeedFollow(feed))
}

func (h *FeedFollowHandler) HandlerGetFeedFollows(w http.ResponseWriter, r *http.Request, user database.User) {
	feed, err := h.DB.GetFeedFollows(r.Context(), user.ID)

	if err != nil {
		response.RespondWithError(w, 400, fmt.Sprintf("Couldn't get feed follow: %v", err))
		return
	}

	response.RespondWithJSON(w, 201, models.DatabaseFeedFollowsToFeedFollows(feed))
}

func (h *FeedFollowHandler) HandleDeleteFeedFollow(w http.ResponseWriter, r *http.Request, user database.User) {
	feedFollowIdStr := chi.URLParam(r, "feeeFollowID")
	feedFollowId, err := uuid.Parse(feedFollowIdStr)
	if err != nil {
		response.RespondWithError(w, 400, fmt.Sprintf("Couldn't parse feedFollowID: %v", err))
		return
	}
	deleteErr := h.DB.DeletFeedFollow(r.Context(), database.DeletFeedFollowParams{
		ID:     feedFollowId,
		UserID: user.ID,
	})
	if deleteErr != nil {
		response.RespondWithError(w, 400, fmt.Sprintf("Couldn't delete feedFollowID: %v", deleteErr))
	}
	response.RespondWithJSON(w, 200, map[string]string{
		"msg": "Unfollow Successful",
	})
}
