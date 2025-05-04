package logging

import (
	"log"

	"go.uber.org/zap"
)

var logger *zap.Logger

func init() {
	var err error

	logger, err = zap.NewDevelopment()
	if err != nil {
		log.Fatalf("can't initialize zap logger: %v", err)
	}
}

func GetLogger() *zap.Logger {
	return logger
}
