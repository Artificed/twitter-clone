package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	userpb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/config"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/internal/client"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/pkg/utils"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func GetGoogleOAuthConfig() *oauth2.Config {
	cfg := config.GetInstance()

	return &oauth2.Config{
		ClientID:     cfg.GoogleClientId,
		ClientSecret: cfg.GoogleClientSecret,
		RedirectURL:  cfg.GoogleRedirectUrl,
		Scopes: []string{
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
			"openid",
			"profile",
		},
		Endpoint: google.Endpoint,
	}
}

type GoogleUserData struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
	Locale        string `json:"locale"`
	Gender        string `json:"gender"`
	Birthday      string `json:"birthday"`
}

func ProcessGoogleAuth(code string) (*string, *string, *GoogleUserData, error) {
	googleOauthConfig := GetGoogleOAuthConfig()

	token, err := googleOauthConfig.Exchange(context.Background(), code)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("code exchange failed: %s", err.Error())
	}

	userData, err := getGoogleUserData(token.AccessToken)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to get user info: %s", err.Error())
	}

	userID, isAdmin, isNewUser, err := findOrCreateUserFromGoogle(userData)
	if err != nil {
		return nil, nil, nil, err
	}

	if isNewUser {
		log.Printf("New user created via Google OAuth: %s (%s)", userData.Name, userData.Email)
	} else {
		log.Printf("Returning user authenticated via Google OAuth: %s (%s)", userData.Name, userData.Email)
	}

	accessToken, refreshToken, err := utils.CreateToken(userID, isAdmin)
	if err != nil {
		return nil, nil, nil, err
	}

	return accessToken, refreshToken, userData, nil
}

func getGoogleUserData(accessToken string) (*GoogleUserData, error) {
	basicInfoResp, err := http.Get("https://www.googleapis.com/oauth2/v2/userinfo?access_token=" + accessToken)
	if err != nil {
		return nil, err
	}
	defer basicInfoResp.Body.Close()

	body, err := io.ReadAll(basicInfoResp.Body)
	if err != nil {
		return nil, err
	}

	var userData GoogleUserData
	if err := json.Unmarshal(body, &userData); err != nil {
		return nil, err
	}

	log.Printf("Retrieved user info for Google user: %s (%s)", userData.Name, userData.Email)
	return &userData, nil
}

func findOrCreateUserFromGoogle(userData *GoogleUserData) (string, bool, bool, error) {
	userClient, conn, err := client.NewUserServiceClient()
	if err != nil {
		return "", false, false, fmt.Errorf("failed to connect to user service: %v", err)
	}
	defer conn.Close()

	isNewUser := false

	findUserReq := &userpb.FindUserByEmailRequest{
		Email: userData.Email,
	}

	findUserRes, err := userClient.FindUserByEmail(context.Background(), findUserReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.NotFound {
			isNewUser = true

			username := generateUsername(userData)
			gender := "male"
			password := "J2$_akjsnaM<"

			dateOfBirth := time.Now().AddDate(-18, 0, 0)

			if userData.Birthday != "" {
				parsedTime, parseErr := time.Parse("2006-01-02", userData.Birthday)
				if parseErr == nil {
					dateOfBirth = parsedTime
					log.Printf("Using birthday from Google profile: %s", dateOfBirth.Format("2006-01-02"))
				} else {
					log.Printf("Couldn't parse birthday '%s', using default: %v", userData.Birthday, parseErr)
				}
			}

			bannerImage := "https://nhtfogyygmdmovhpbnta.supabase.co/storage/v1/object/public/tpa-web-files/banners/default-banner.png"

			registerReq := &userpb.RegisterUserRequest{
				Name:                   userData.Name,
				Username:               username,
				Email:                  userData.Email,
				Password:               password,
				ConfirmPassword:        password,
				Gender:                 gender,
				ProfileImageUrl:        userData.Picture,
				BannerImageUrl:         bannerImage,
				DateOfBirth:            timestamppb.New(dateOfBirth),
				SubscribedToNewsletter: false,
				VerificationCode:       "google-oauth",
			}

			log.Printf("Creating new user from Google login: %s (%s)", userData.Name, userData.Email)

			registerRes, err := userClient.RegisterUser(context.Background(), registerReq)
			if err != nil {
				log.Printf("Failed to create user from Google login: %v", err)
				return "", false, false, fmt.Errorf("failed to create user: %v", err)
			}

			return registerRes.User.Id, registerRes.User.IsAdmin, isNewUser, nil
		}

		return "", false, false, fmt.Errorf("error finding user by email: %v", err)
	}

	log.Printf("Found existing user with email %s: %s", userData.Email, findUserRes.User.Id)

	userID := findUserRes.User.Id
	isAdmin := findUserRes.User.IsAdmin

	return userID, isAdmin, isNewUser, nil
}

func generateUsername(userData *GoogleUserData) string {
	username := strings.Split(userData.Email, "@")[0]
	randomNum := 1000 + time.Now().UnixNano()%9000
	return fmt.Sprintf("%s%d", username, randomNum)
}

func GetGoogleAuthURL(redirectURL string) (string, error) {
	googleOauthConfig := &oauth2.Config{
		ClientID:     config.GetInstance().GoogleClientId,
		ClientSecret: config.GetInstance().GoogleClientSecret,
		RedirectURL:  redirectURL,
		Scopes: []string{
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
			"openid",
			"profile",
		},
		Endpoint: google.Endpoint,
	}

	state := fmt.Sprintf("st%d", time.Now().UnixNano())
	authURL := googleOauthConfig.AuthCodeURL(state, oauth2.AccessTypeOffline)

	log.Printf("Generated Google auth URL with redirect to: %s", redirectURL)
	return authURL, nil
}
