package router

import (
	"github.com/Mihir2423/rssaggregator/internal/database"
	"github.com/Mihir2423/rssaggregator/internal/handler"
	"github.com/Mihir2423/rssaggregator/internal/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

func NewRouter(db *database.Queries) *chi.Mux {
	router := chi.NewRouter()

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	userHandler := handler.NewUserHandler(db)
	feedHandler := handler.NewFeedHandler(db)
	feedFollowHandler := handler.NewFeedFollowHandler(db)
	healthHandler := handler.NewHealthHandler()
	errorHandler := handler.NewErrorHandler()
	authMiddleware := middleware.NewAuthMiddleware(db)

	v1Router := chi.NewRouter()
	v1Router.Get("/ready", healthHandler.HandlerReadiness)
	v1Router.Get("/err", errorHandler.HandleErr)
	v1Router.Post("/users", userHandler.HandlerCreateUser)
	v1Router.Get("/users", authMiddleware.MiddlewareAuth(userHandler.HandlerGetUser))
	v1Router.Post("/feeds", authMiddleware.MiddlewareAuth(feedHandler.HandlerCreateFeed))
	v1Router.Get("/feeds", feedHandler.HandlerGetFeeds)
	v1Router.Post("/feed_follows", authMiddleware.MiddlewareAuth(feedFollowHandler.HandlerCreateFeedFeedFollow))
	v1Router.Get("/feed_follows", authMiddleware.MiddlewareAuth(feedFollowHandler.HandlerGetFeedFollows))
	v1Router.Delete("/feed_follows/{feeeFollowID}", authMiddleware.MiddlewareAuth(feedFollowHandler.HandleDeleteFeedFollow))
	v1Router.Get("/posts", authMiddleware.MiddlewareAuth(userHandler.HandleGetPostForUser))

	router.Mount("/v1", v1Router)

	return router
}
