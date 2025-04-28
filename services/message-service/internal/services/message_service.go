package services

import (
	"fmt"
	"log"
	"strconv"

	"github.com/Acad600-TPA/WEB-PL-242/services/message-service/config" // Import config
	"gopkg.in/gomail.v2"
)

func SendVerificationEmail(to string, code int) error {
	cfg := config.GetInstance() 

	subject := "Your Verification Code"
	body := fmt.Sprintf("Your verification code is: <strong>%d</strong>", code)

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

	log.Printf("Attempting to send verification email to %s via %s:%d", to, cfg.SMTPHost, port)

	if err := d.DialAndSend(m); err != nil {
		log.Printf("Error sending email to %s: %v", to, err)
		return err
	}

	log.Printf("Successfully sent verification email to %s", to)
	return nil
}
