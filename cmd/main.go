package main

import (
	"log"
	"microblogvsroman/internal/handlers"
	"microblogvsroman/internal/service"
	"net/http"
)

func main() {
	svc := service.New()
	mux := http.NewServeMux()
	handlers.RegisterRoutes(mux, svc)

	const addr = ":8080"
	log.Printf("microblog server listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
