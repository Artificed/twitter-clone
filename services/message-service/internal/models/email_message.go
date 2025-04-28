package models

type EmailMessage struct {
	To      []string
	Subject string
	Body    string
	IsHTML  bool
}
