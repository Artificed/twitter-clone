package userdto

type FindUserByUsernameResponse struct {
	ID       string `json:"id" gorm:"primary_key;"`
	Username string `json:"username"`
	Password string `json:"password"`
}
