package main

import (
	"log"
	"net/http"
	"os"

	"github.com/khanaarsalan007/evra-ocpp/internal/api"
	"github.com/khanaarsalan007/evra-ocpp/internal/session"
	"github.com/khanaarsalan007/evra-ocpp/internal/store"
)

func main() {
	addr := ":8080"
	if v := os.Getenv("PORT"); v != "" {
		addr = ":" + v
	}

	st := store.New()
	svc := session.NewService(st)
	h := &api.Handlers{Sessions: svc}
	srv := api.NewRouter(h)

	log.Printf("EVRA OCPP Session Integrity Service listening on %s", addr)
	if err := http.ListenAndServe(addr, srv); err != nil {
		log.Fatal(err)
	}
}
