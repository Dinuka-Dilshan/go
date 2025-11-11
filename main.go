package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type Handler struct{}

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	res, err := json.Marshal(struct {
		Name string `json:"name"`
	}{Name: "dinuka"})

	if err != nil {
		log.Fatal(err)
	}
	w.Write(res)
}

func main() {
	server := http.Server{
		Addr:        ":3001",
		Handler:     Handler{},
		IdleTimeout: time.Minute,
	}

	err := server.ListenAndServe()
	if err != nil {
		if err != http.ErrServerClosed {
			panic(err)
		}
	}

}
