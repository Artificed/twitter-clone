package services

import (
	"fmt"
	"log"
	"strconv"

	"github.com/Acad600-TPA/WEB-PL-242/services/message-service/config"
	"gopkg.in/gomail.v2"
)

func SendRegistrationSuccessEmail(to, username string) error {
	cfg := config.GetInstance()

	subject := "Registration Successful"
	body := fmt.Sprintf(
		"Hello <strong>%s</strong>,<br><br>Welcome! Your registration was successful.<br>We're excited to have you on board!",
		username,
	)

	m := gomail.NewMessage()
	m.SetHeader("From", cfg.From)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	port, err := strconv.Atoi(cfg.SMTPPort)
	if err != nil {
		log.Printf("Error converting SMTP port '%s' to int: %v", cfg.SMTPPort, err)
		return fmt.Errorf("invalid SMTP port configuration: %w", err)
	}

	d := gomail.NewDialer(cfg.SMTPHost, port, cfg.Username, cfg.Password)

	log.Printf("Attempting to send registration success email to %s via %s:%d", to, cfg.SMTPHost, port)

	if err := d.DialAndSend(m); err != nil {
		log.Printf("Error sending registration success email to %s: %v", to, err)
		return err
	}

	log.Printf("Successfully sent registration success email to %s", to)
	return nil
}
