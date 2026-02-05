package main

import "net/http"

// have to use if u want to define http handler
func handleErr(w http.ResponseWriter, r *http.Request) {
	respondWithError(w, 400, "Something went wrong")
}
