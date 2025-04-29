package main

import (
	"log"

	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/config"
)

func main() {
	log.Printf("Content service is running")
	conf := config.GetInstance()
	log.Printf("Listening on port", conf.GRPCPort)

	select {}
}
