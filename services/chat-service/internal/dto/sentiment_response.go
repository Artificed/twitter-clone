package dto

type SentimentResponse struct {
	InputText              string `json:"input_text"`
	PredictedCategoryCode  int    `json:"predicted_category_code"`
	PredictedCategoryLabel string `json:"predicted_category_label"`
}
