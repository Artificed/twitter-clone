package models

type VerificationMessage struct {
	Email            string `json:"email"`
	VerificationCode int    `json:"verification_code"`
}
