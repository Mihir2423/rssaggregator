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

type UserHandler struct {
	DB *database.Queries
}

func NewUserHandler(db *database.Queries) *UserHandler {
	return &UserHandler{DB: db}
}

func (h *UserHandler) HandlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Name string `json:"name"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		response.RespondWithError(w, 400, fmt.Sprintf("Error parsing JSON: %v", err))
		return
	}

	user, err := h.DB.CreateUser(r.Context(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      params.Name,
	})

	if err != nil {
		response.RespondWithError(w, 400, fmt.Sprintf("Couldn't create user: %v", err))
		return
	}

	response.RespondWithJSON(w, 201, models.DatabaseUserToUser(user))
}

func (h *UserHandler) HandlerGetUser(w http.ResponseWriter, r *http.Request, user database.User) {
	response.RespondWithJSON(w, 200, models.DatabaseUserToUser(user))
}

func (h *UserHandler) HandleGetPostForUser(w http.ResponseWriter, r *http.Request, user database.User) {
	posts, err := h.DB.GetPostsForUser(r.Context(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  10,
	})
	if err != nil {
		response.RespondWithError(w, 400, fmt.Sprintf("Couldn't get posts: %v", err))
		return
	}
	response.RespondWithJSON(w, 200, models.DatabasePostsToPosts(posts))
}
