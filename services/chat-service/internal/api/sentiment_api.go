package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/config"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/dto"
)

func SendSentimentRequest(sentimentRequest dto.SentimentRequest) (*dto.SentimentResponse, error) {
	conf := config.GetInstance()

	url := conf.AIServiceAddress + "/predict"

	requestPayload := dto.SentimentRequest{
		Text: sentimentRequest.Text,
	}

	jsonData, err := json.Marshal(requestPayload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %v", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to send POST request: %v", err)
	}
	defer resp.Body.Close()

	var sentimentResponse dto.SentimentResponse
	if err := json.NewDecoder(resp.Body).Decode(&sentimentResponse); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return &sentimentResponse, nil
}
