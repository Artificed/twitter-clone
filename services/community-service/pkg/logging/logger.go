package logging

import (
	"errors"
	"log"

	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/config"
	"go.uber.org/zap"
)

var logger *zap.Logger

func init() {
	var err error

	conf := config.GetInstance()

	if conf.LogMode == "Production" {
		logger, err = zap.NewProduction()
	} else if conf.LogMode == "Development" {
		logger, err = zap.NewDevelopment()
	} else {
		err = errors.New("invalid logging mode")
	}

	if err != nil {
		log.Fatalf("can't initialize zap logger: %v", err)
	}
}

func GetLogger() *zap.Logger {
	return logger
}
