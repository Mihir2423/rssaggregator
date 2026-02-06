package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	"github.com/Mihir2423/rssaggregator/internal/config"
	"github.com/Mihir2423/rssaggregator/internal/database"
	"github.com/Mihir2423/rssaggregator/internal/router"
	"github.com/Mihir2423/rssaggregator/internal/scraper"
	_ "github.com/lib/pq"
)

func main() {
	cfg := config.Load()

	conn, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		log.Fatal("Not able to connect to db: ", err)
	}

	db := database.New(conn)

	scrapr := scraper.NewScraper(db)
	go scrapr.StartScraping(10, time.Minute)

	router := router.NewRouter(db)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	log.Println("Server started on port", cfg.Port)
	log.Fatal(srv.ListenAndServe())
}
