package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/config"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/db"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/pkg/logging" 
	"go.uber.org/zap"   
)

func main() {
	logger := logging.GetLogger()
	defer logger.Sync()  

	conf := config.GetInstance()
	logger.Info("Listening on port", zap.String("port", conf.GRPCPort)) 

	logger.Info("Attempting database migration...") 
	db.Migrate()                           
	logger.Info("Migration attempted.") 

	// log.Println("Attempting database seeding...") // Original comment preserved
	// db.Seed() // Original comment preserved
	// log.Println("Seeding attempted.") // Original comment preserved

	// dbInstance := db.GetDB() // Original comment preserved


	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down chat service...")    
	logger.Info("Chat service shut down gracefully.") 
}
