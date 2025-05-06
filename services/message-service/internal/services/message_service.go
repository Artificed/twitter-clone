package services

import (
	"fmt"
	"log"
	"strconv"
	"strings" 

	"github.com/Acad600-TPA/WEB-PL-242/services/message-service/config"          
	"github.com/Acad600-TPA/WEB-PL-242/services/message-service/internal/models" 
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

func ProcessAndSendNotificationEmail(msg *models.NotificationMessage) error {
	cfg := config.GetInstance()

	subject, body := formatNotificationEmail(msg)

	m := gomail.NewMessage()
	m.SetHeader("From", cfg.From) 
	m.SetHeader("To", msg.ReceiverEmail)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	port, err := strconv.Atoi(cfg.SMTPPort)
	if err != nil {
		log.Printf("Error converting SMTP port '%s' to int for notification %s: %v", cfg.SMTPPort, msg.NotificationID, err)
		return fmt.Errorf("invalid SMTP port configuration: %w", err)
	}
	d := gomail.NewDialer(cfg.SMTPHost, port, cfg.Username, cfg.Password)

	log.Printf("Attempting to send notification email to %s (NotifID: %s) via %s:%d", msg.ReceiverEmail, msg.NotificationID, cfg.SMTPHost, port)
	if err := d.DialAndSend(m); err != nil {
		log.Printf("Error sending notification email to %s (NotifID: %s): %v", msg.ReceiverEmail, msg.NotificationID, err)
		return err 
	}

	log.Printf("Successfully sent notification email to %s (NotifID: %s)", msg.ReceiverEmail, msg.NotificationID)
	return nil 
}

func formatNotificationEmail(msg *models.NotificationMessage) (subject, body string) {
	subject = "You have a new notification"
	senderDisplay := msg.SenderName
	if senderDisplay == "" {
		senderDisplay = msg.SenderUsername
	}
	if senderDisplay == "" {
		senderDisplay = "Someone"
	}

	var actionText string
	var contextLink string 

	switch msg.NotificationType {
	case models.NotificationTypeLike:
		subject = fmt.Sprintf("%s liked your post!", senderDisplay)
		actionText = fmt.Sprintf(`<strong>%s</strong> liked your post.`, senderDisplay)
		if msg.ThreadID != nil {
			contextLink = fmt.Sprintf("https://yourapp.com/thread/%s", *msg.ThreadID)
		}
	case models.NotificationTypeRepost:
		subject = fmt.Sprintf("%s reposted your post!", senderDisplay)
		actionText = fmt.Sprintf(`<strong>%s</strong> reposted your post.`, senderDisplay)
		if msg.ThreadID != nil {
			contextLink = fmt.Sprintf("https://yourapp.com/thread/%s", *msg.ThreadID)
		}
	case models.NotificationTypeFollow:
		subject = fmt.Sprintf("%s started following you!", senderDisplay)
		actionText = fmt.Sprintf(`<strong>%s</strong> (@%s) started following you.`, senderDisplay, msg.SenderUsername)
		if msg.SenderID != "" {
			contextLink = fmt.Sprintf("https://yourapp.com/user/%s", msg.SenderID) 
		}
	case models.NotificationTypeMention:
		subject = fmt.Sprintf("%s mentioned you in a post!", senderDisplay)
		actionText = fmt.Sprintf(`<strong>%s</strong> mentioned you in a post.`, senderDisplay)
		if msg.ThreadID != nil {
			contextLink = fmt.Sprintf("https://yourapp.com/thread/%s", *msg.ThreadID)
		}
	case models.NotificationTypeCommunity: 
		subject = "New activity in your community"
		actionText = "There's new activity involving you in a community"
		if msg.Message != nil && *msg.Message != "" {
			actionText += fmt.Sprintf("<br>Message: %s", *msg.Message)
		}
		if msg.CommunityID != nil {
			contextLink = fmt.Sprintf("https://yourapp.com/community/%s", *msg.CommunityID)
		}
	default:
		actionText = fmt.Sprintf(`<strong>%s</strong> triggered a notification of type: %s`, senderDisplay, msg.NotificationType)
		if msg.Message != nil && *msg.Message != "" {
			actionText += fmt.Sprintf("<br>Message: %s", *msg.Message)
		}
	}

	var bodyBuilder strings.Builder
	bodyBuilder.WriteString("<!DOCTYPE html><html><head><title>" + subject + "</title></head>")
	bodyBuilder.WriteString("<body style='font-family: sans-serif;'>")
	bodyBuilder.WriteString(fmt.Sprintf("<h2>Hi %s,</h2>", msg.ReceiverName))
	bodyBuilder.WriteString("<p>" + actionText + "</p>")

	if contextLink != "" {
		bodyBuilder.WriteString(fmt.Sprintf("<p><a href='%s' style='padding: 10px 15px; background-color: #007bff; color: white; text-decoration: none; border-radius: 5px;'>View Details</a></p>", contextLink))
	}

	bodyBuilder.WriteString("<br><p>Thanks,<br>The TPA-Web Team</p>")
	bodyBuilder.WriteString("</body></html>")

	body = bodyBuilder.String()

	return subject, body
}
