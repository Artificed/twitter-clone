package main

import (
	"log"
	"net/http"

	"github.com/Artificed/TPA-Web/services/message-service/config"
)

func main() {
	conf := config.GetInstance()

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	log.Printf("[message-service] Starting server on port %s...", conf.SMTPPort)
	err := http.ListenAndServe(":"+conf.SMTPPort, nil)
	if err != nil {
		log.Fatalf("[message-service] Failed to start server: %v", err)
	}
}
