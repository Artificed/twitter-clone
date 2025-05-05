package chatdto

type UserSummary struct {
    ID              string `json:"id"`
    Name            string `json:"name"`
    Username        string `json:"username"`
    ProfileImageUrl string `json:"profile_image_url"`
    IsVerified      bool   `json:"is_verified"`
}

type GetChatParticipantsResponse struct {
    Participants []UserSummary `json:"participants"`
}