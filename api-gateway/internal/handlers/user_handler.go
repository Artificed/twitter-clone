package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/auth"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/user"
	authdto "github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/dtos/auth"
	userdto "github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/dtos/user"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/utils"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/pkg/logging"
	authpb "github.com/Acad600-TPA/WEB-PL-242/proto/auth"
	pbsecurity "github.com/Acad600-TPA/WEB-PL-242/proto/security_question"
	userpb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserHandler struct {
	userClient user.Client
	authClient auth.Client
}

func NewUserHandler(userClient user.Client, authClient auth.Client) *UserHandler {
	return &UserHandler{
		userClient: userClient,
		authClient: authClient,
	}
}

// FindUserByUsername godoc
// @Summary Find user by username
// @Description Get a user by their username
// @Tags users
// @Accept json
// @Produce json
// @Param username path string true "Username"
// @Success 200 {object} userdto.FindUserByUsernameResponse
// @Failure 400 {object} map[string]string "error": "Username field is required!" or gRPC InvalidArgument message
// @Failure 404 {object} map[string]string "error": "User not found"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /find-user/{username} [get]
func (h *UserHandler) FindUserByUsername(c *gin.Context) {
	username := c.Param("username")

	if username == "" {
		c.JSON(http.StatusBadRequest, errors.New("username field is required"))
		return
	}

	grpcRequest := &userpb.FindUserByUsernameRequest{
		Username: username,
	}

	userProto, err := h.userClient.FindUserByUsername(c.Request.Context(), grpcRequest)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.NotFound:
				c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			case codes.InvalidArgument:
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable"})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred communicating with the user service"})
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred"})
		}
		return
	}

	userModel := userdto.FindUserByUsernameResponse{
		ID:       userProto.Id,
		Username: userProto.Username,
		Password: userProto.PasswordHash,
	}

	c.JSON(http.StatusOK, userModel)
}

// FindUserById godoc
// @Summary Find a user by ID
// @Description Find a user by their unique ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} userdto.FindUserByIdResponse
// @Failure 400 {object} map[string]string "error": "ID field is required!" or gRPC InvalidArgument message
// @Failure 404 {object} map[string]string "error": "User not found"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /find-user-by-id/{id} [get]
func (h *UserHandler) FindUserById(c *gin.Context) {
	id := c.Param("id")

	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID field is required"})
		return
	}

	grpcRequest := &userpb.FindUserByIdRequest{
		Id: id,
	}

	userProto, err := h.userClient.FindUserById(c.Request.Context(), grpcRequest)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.NotFound:
				c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			case codes.InvalidArgument:
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable"})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred communicating with the user service"})
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred"})
		}
		return
	}

	userModel := userdto.FindUserByIdResponse{
		ID:       userProto.Id,
		Username: userProto.Username,
		Password: userProto.PasswordHash,
	}

	c.JSON(http.StatusOK, userModel)
}

// RegisterUser godoc
// @Summary Register a new user
// @Description Register a new user (profile and banner images are required)
// @Tags users
// @Accept multipart/form-data
// @Produce json
// @Param name             formData string true  "Name"
// @Param username         formData string true  "Username"
// @Param email            formData string true  "Email"
// @Param password         formData string true  "Password"
// @Param confirm_password formData string true  "Confirm Password"
// @Param gender           formData string false "Gender"
// @Param profile_image    formData file   true  "Profile Image"
// @Param banner_image     formData file   true  "Banner Image"
// @Param date_of_birth    formData string false "Date of Birth" format(date)
// @Param security_question_data formData string false "Security Questions and Answers as JSON array. Example: [{\"question\":\"What is your pet's name?\",\"answer\":\"Fluffy\"}]"
// @Param subscribed_to_newsletter formData boolean false "Subscribed to newsletter"
// @Success 201 {object} userdto.RegisterUserResponse
// @Failure 400 {object} map[string]string "Validation error or gRPC InvalidArgument message"
// @Failure 500 {object} map[string]string "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /register [post]
func (h *UserHandler) RegisterUser(c *gin.Context) {
	req, err := userdto.ParseRegisterUserRequest(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var profileImageUrl, bannerImageUrl string

	if req.ProfileImage == nil || req.BannerImage == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": errors.New("profile image and banner image needs to be set")})
		return
	}

	profileImageUrl, err = utils.UploadImageToSupabase(req.ProfileImage, "profiles/"+req.ProfileImage.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload profile image to supabase: " + err.Error()})
		return
	}

	bannerImageUrl, err = utils.UploadImageToSupabase(req.BannerImage, "banners/"+req.BannerImage.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload banner image to supabase: " + err.Error()})
		return
	}

	var securityQuestions []*userpb.SecurityQuestionData
	for _, q := range req.SecurityQuestionData {
		securityQuestions = append(securityQuestions, &userpb.SecurityQuestionData{
			Question: q.Question,
			Answer:   q.Answer,
		})
	}

	grpcReq := &userpb.RegisterUserRequest{
		Name:                   req.Name,
		Username:               req.Username,
		Email:                  req.Email,
		Password:               req.Password,
		ConfirmPassword:        req.ConfirmPassword,
		Gender:                 req.Gender,
		ProfileImageUrl:        profileImageUrl,
		BannerImageUrl:         bannerImageUrl,
		DateOfBirth:            timestamppb.New(req.DateOfBirth),
		SecurityQuestionData:   securityQuestions,
		SubscribedToNewsletter: req.SubscribedToNewsletter,
		VerificationCode:       req.VerificationCode,
	}

	if !req.DateOfBirth.IsZero() {
		grpcReq.DateOfBirth = timestamppb.New(req.DateOfBirth)
	}

	res, err := h.userClient.RegisterUser(c.Request.Context(), grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.InvalidArgument:
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable"})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred communicating with the user service"})
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred"})
		}
		return
	}

	user := res.User
	userModel := userdto.RegisterUserResponse{
		ID:                     user.Id,
		Name:                   user.Name,
		Username:               user.Username,
		Email:                  user.Email,
		Gender:                 user.Gender,
		ProfileImageUrl:        user.ProfileImageUrl,
		BannerImageUrl:         user.BannerImageUrl,
		DateOfBirth:            user.DateOfBirth.AsTime(),
		Bio:                    user.Bio,
		IsAdmin:                user.IsAdmin,
		IsVerified:             user.IsVerified,
		IsActive:               user.IsActive,
		IsBanned:               user.IsBanned,
		IsPrivate:              user.IsPrivate,
		PinnedThreadID:         user.PinnedThreadId,
		PinnedReplyID:          user.PinnedReplyId,
		CreatedAt:              user.CreatedAt.AsTime(),
		UpdatedAt:              user.UpdatedAt.AsTime(),
		LastLoginAt:            user.LastLoginAt.AsTime(),
		SubscribedToNewsletter: user.SubscribedToNewsletter,
	}

	c.JSON(http.StatusCreated, userModel)
}

// GetCurrentUserProfile godoc
// @Summary Get Current User Profile
// @Description Retrieves the profile information for the currently authenticated user.
// @Tags users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} authdto.UserProfileResponse
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "Auth service unavailable"
// @Router /users/me [get]
func (h *UserHandler) GetCurrentUserProfile(c *gin.Context) {
	// Tokens are expected to be in headers, handled by middleware
	authToken := c.GetHeader("Authorization")
	refreshToken := c.GetHeader("X-Refresh-Token")

	// Remove "Bearer " prefix if present
	if len(authToken) > 7 && authToken[:7] == "Bearer " {
		authToken = authToken[7:]
	} else {
		// Middleware should have caught missing/invalid header, but double-check
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Authorization header"})
		return
	}

	grpcReq := &authpb.GetCurrentUserRequest{
		AuthToken:    authToken,
		RefreshToken: refreshToken,
	}

	resp, err := h.authClient.GetCurrentUser(c.Request.Context(), grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.Unauthenticated:
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: " + st.Message()})
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Auth service unavailable"})
			default:
				fmt.Printf("GetCurrentUserProfile failed with unexpected gRPC error: %v\n", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			}
		} else {
			fmt.Printf("GetCurrentUserProfile failed: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		}
		return
	}

	// Map response to DTO
	userProfile := authdto.UserProfileResponse{
		Name:            resp.Name,
		Username:        resp.Username,
		ProfileImageUrl: resp.ProfileImageUrl,
	}

	// Note: New tokens, if generated during the GetCurrentUser call (via VerifyToken),
	// should have been set as headers by the AuthRequiredMiddleware already.
	// This handler just returns the profile data.

	c.JSON(http.StatusOK, userProfile)
}

// GetSuggestedUsers godoc
// @Summary Get Suggested Users
// @Description Retrieves a list of suggested users, typically based on follower count or other criteria.
// @Tags users
// @Produce json
// @Param limit query int false "Number of suggestions to return (default: 5, max: 50)" minimum(1) maximum(50)
// @Success 200 {object} userdto.GetSuggestedUsersResponseDTO
// @Failure 400 {object} map[string]string "error": "Invalid limit parameter" or gRPC InvalidArgument message
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/suggested [get]
func (h *UserHandler) GetSuggestedUsers(c *gin.Context) {
	var req userdto.GetSuggestedUsersRequest
	// Bind query parameters
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid limit parameter: " + err.Error()})
		return
	}

	grpcReq := &userpb.GetSuggestedUsersRequest{
		Limit: 3,
	}

	res, err := h.userClient.GetSuggestedUsers(c.Request.Context(), grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.InvalidArgument:
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable"})
			default:
				fmt.Printf("GetSuggestedUsers failed with unexpected gRPC error: %v\n", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred communicating with the user service"})
			}
		} else {
			fmt.Printf("GetSuggestedUsers failed: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred"})
		}
		return
	}

	suggestedUsersDTO := make([]*userdto.SuggestedUserDTO, 0, len(res.SuggestedUsers))
	for _, suggestedUserProto := range res.SuggestedUsers {
		suggestedUsersDTO = append(suggestedUsersDTO, &userdto.SuggestedUserDTO{
			UserID:          suggestedUserProto.UserId,
			Name:            suggestedUserProto.Name,
			Username:        suggestedUserProto.Username,
			IsVerified:      suggestedUserProto.IsVerified,
			ProfileImageURL: suggestedUserProto.ProfileImageUrl,
			FollowerCount:   suggestedUserProto.FollowerCount,
		})
	}

	responseDTO := userdto.GetSuggestedUsersResponseDTO{
		SuggestedUsers: suggestedUsersDTO,
	}

	c.JSON(http.StatusOK, responseDTO)
}

// GetUserProfile godoc
// @Summary Get User Profile
// @Description Retrieves the profile information for a specific user, including viewer-specific context (following/blocking status).
// @Tags users
// @Produce json
// @Param user_id path string true "The UUID of the user whose profile is being requested"
// @Security BearerAuth
// @Success 200 {object} userdto.GetUserProfileResponse
// @Failure 400 {object} map[string]string "error": "Invalid user ID format" or gRPC InvalidArgument message
// @Failure 401 {object} map[string]string "error": "Unauthorized" // If viewer ID is missing
// @Failure 404 {object} map[string]string "error": "User not found"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/{user_id}/profile [get]
func (h *UserHandler) GetUserProfile(c *gin.Context) {
	var req userdto.GetUserProfileRequest
	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID format: " + err.Error()})
		return
	}

	// Get the viewer's ID from the context (set by AuthRequiredMiddleware)
	viewerUserID, exists := c.Get("user_id")
	if !exists {
		// This should ideally not happen if middleware is applied correctly
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: Viewer user ID not found in context"})
		return
	}

	viewerUserIDStr, ok := viewerUserID.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error: Viewer user ID has unexpected type"})
		return
	}

	grpcReq := &userpb.GetUserProfileRequest{
		ProfileUserId: req.ProfileUserID,
		ViewerUserId:  viewerUserIDStr,
	}

	res, err := h.userClient.GetUserProfile(c.Request.Context(), grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.NotFound:
				c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			case codes.InvalidArgument:
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable"})
			default:
				fmt.Printf("GetUserProfile failed with unexpected gRPC error: %v\n", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred communicating with the user service"})
			}
		} else {
			fmt.Printf("GetUserProfile failed: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred"})
		}
		return
	}

	// Map gRPC response to DTO
	profileResponse := userdto.GetUserProfileResponse{
		ID:              res.Id,
		Name:            res.Name,
		Username:        res.Username,
		Bio:             res.Bio,
		ProfileImageURL: res.ProfileImageUrl,
		BannerImageURL:  res.BannerImageUrl,
		IsVerified:      res.IsVerified,
		JoinedAt:        res.JoinedAt.AsTime(),
		FollowingCount:  res.FollowingCount,
		FollowersCount:  res.FollowersCount,
		IsPrivate:       res.IsPrivate,
		PinnedThreadID:  res.PinnedThreadId,
		PinnedReplyID:   res.PinnedReplyId,

		// Viewer-specific fields (will be nil if not applicable or not viewing another user)
		IsFollowing:      res.IsFollowing,
		IsBlocked:        res.IsBlocked,
		IsBlockingViewer: res.IsBlockingViewer,

		// Own-profile fields (will be nil if not viewing own profile or not provided)
		Email:                  res.Email,
		Gender:                 res.Gender,
		SubscribedToNewsletter: res.SubscribedToNewsletter,
	}

	// Handle timestamp conversion for DateOfBirth (it's optional in proto)
	if res.DateOfBirth != nil {
		dob := res.DateOfBirth.AsTime()
		profileResponse.DateOfBirth = &dob
	}

	c.JSON(http.StatusOK, profileResponse)
}

// UpdateUser godoc
// @Summary Update Current User Profile
// @Description Allows the authenticated user to update their profile information. Only provided fields will be updated.
// @Tags users
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param name                   formData string  false "New name (min 5 chars, letters/spaces only)"
// @Param username               formData string  false "New username"
// @Param email                  formData string  false "New email (valid format)"
// @Param password               formData string  false "New password (meets complexity requirements)"
// @Param gender                 formData string  false "New gender ('male' or 'female')"
// @Param profile_image          formData file    false "New profile image file"
// @Param banner_image           formData file    false "New banner image file"
// @Param date_of_birth          formData string  false "New date of birth (YYYY-MM-DD)" format(date)
// @Param bio                    formData string  false "New bio"
// @Param is_private             formData boolean false "Set account privacy (true/false)"
// @Param subscribed_to_newsletter formData boolean false "Update newsletter subscription (true/false)"
// @Success 200 {object} userdto.GetUserProfileResponse "Successfully updated profile"
// @Failure 400 {object} map[string]string "error": "Validation error, invalid input, or gRPC InvalidArgument"
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 404 {object} map[string]string "error": "User not found (should not happen for authenticated user)"
// @Failure 409 {object} map[string]string "error": "Username or email already taken" // From gRPC AlreadyExists
// @Failure 500 {object} map[string]string "error": "Internal server error (e.g., image upload failed)"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/me [patch]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	// 1. Get Authenticated User ID
	userIDRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: User ID not found in context"})
		return
	}
	userID, ok := userIDRaw.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error: User ID has unexpected type"})
		return
	}

	// 2. Parse Request Data
	req, err := userdto.ParseUpdateUserRequest(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse request: " + err.Error()})
		return
	}

	// 3. Handle Image Uploads (if provided)
	var profileImageUrl, bannerImageUrl *string // Use pointers to represent optionality

	if req.ProfileImage != nil {
		url, err := utils.UploadImageToSupabase(req.ProfileImage, "profiles/"+userID+"_"+req.ProfileImage.Filename) // Add user ID prefix
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload profile image: " + err.Error()})
			return
		}
		profileImageUrl = &url
	}

	if req.BannerImage != nil {
		url, err := utils.UploadImageToSupabase(req.BannerImage, "banners/"+userID+"_"+req.BannerImage.Filename) // Add user ID prefix
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload banner image: " + err.Error()})
			return
		}
		bannerImageUrl = &url
	}

	// 4. Construct gRPC Request
	grpcReq := &userpb.UpdateUserRequest{
		Id: userID, // Update the authenticated user
		// Assign optional fields only if they were provided in the HTTP request
		Name:                   req.Name,
		Username:               req.Username,
		Email:                  req.Email,
		Password:               req.Password, // Pass the new password if provided
		Gender:                 req.Gender,
		Bio:                    req.Bio,
		ProfileImageUrl:        profileImageUrl,
		BannerImageUrl:         bannerImageUrl,
		IsPrivate:              req.IsPrivate,
		SubscribedToNewsletter: req.SubscribedToNewsletter,
	}

	// Handle parsed DateOfBirth
	if req.ParsedDateOfBirth != nil {
		grpcReq.DateOfBirth = timestamppb.New(*req.ParsedDateOfBirth)
	}

	// 5. Call gRPC Client
	res, err := h.userClient.UpdateUser(c.Request.Context(), grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.InvalidArgument:
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.NotFound: // Should technically not happen for authenticated user update
				c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			case codes.AlreadyExists: // Username or email conflict
				c.JSON(http.StatusConflict, gin.H{"error": st.Message()})
			case codes.Unauthenticated: // Should be caught by middleware
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable"})
			default:
				fmt.Printf("UpdateUser failed with unexpected gRPC error: %v\n", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred communicating with the user service"})
			}
		} else {
			fmt.Printf("UpdateUser failed: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred"})
		}
		return
	}

	profileResponse := userdto.GetUserProfileResponse{
		ID:              res.User.Id,
		Name:            res.User.Name,
		Username:        res.User.Username,
		Bio:             res.User.Bio,
		ProfileImageURL: res.User.ProfileImageUrl,
		BannerImageURL:  res.User.BannerImageUrl,
		IsVerified:      res.User.IsVerified,
		JoinedAt:        res.User.JoinedAt.AsTime(),
		FollowingCount:  res.User.FollowingCount,
		FollowersCount:  res.User.FollowersCount,
		IsPrivate:       res.User.IsPrivate,
		PinnedThreadID:  res.User.PinnedThreadId,
		PinnedReplyID:   res.User.PinnedReplyId,

		Email:                  res.User.Email,
		Gender:                 res.User.Gender,
		SubscribedToNewsletter: res.User.SubscribedToNewsletter,
	}
	if res.User.DateOfBirth != nil {
		dob := res.User.DateOfBirth.AsTime()
		profileResponse.DateOfBirth = &dob
	}

	c.JSON(http.StatusOK, profileResponse)
}

// UpdateUserPinnedItem godoc
// @Summary Pin or Unpin Item for Current User
// @Description Allows the authenticated user to pin a thread or reply to their profile, or unpin the current item.
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param pinRequest body userdto.UpdateUserPinnedItemRequest true "Item ID to pin. Send empty string or omit to unpin."
// @Success 200 {object} userdto.UpdateUserPinnedItemResponse "Successfully updated pinned item"
// @Failure 400 {object} map[string]string "error": "Invalid request body" or "Invalid item ID format" or gRPC InvalidArgument
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 404 {object} map[string]string "error": "Item not found" // From gRPC NotFound
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/me/pin [patch]
func (h *UserHandler) UpdateUserPinnedItem(c *gin.Context) {
	// 1. Get Authenticated User ID
	userIDRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: User ID not found in context"})
		return
	}
	userID, ok := userIDRaw.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error: User ID has unexpected type"})
		return
	}

	// 2. Bind Request Body
	var req userdto.UpdateUserPinnedItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	// ItemID can be empty for unpinning, which is valid.
	// The user service will handle validation if a non-empty ID is provided.

	// 3. Call gRPC Client
	err := h.userClient.UpdateUserPinnedItem(c.Request.Context(), userID, req.ItemID)
	// err := h.userClient.UpdateUserPinnedItem(c.Request.Context(), userID, req.ItemID)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.InvalidArgument:
				// Could be invalid user ID (unlikely here) or invalid item ID format
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.NotFound:
				// Could be user not found (unlikely here) or item not found
				c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
			case codes.Unauthenticated: // Should be caught by middleware
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable"})
			default:
				fmt.Printf("UpdateUserPinnedItem failed with unexpected gRPC error: %v\n", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred communicating with the user service"})
			}
		} else {
			fmt.Printf("UpdateUserPinnedItem failed: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred"})
		}
		return
	}

	// 4. Return Success Response
	message := "Successfully unpinned item."
	if req.ItemID != "" {
		message = fmt.Sprintf("Successfully pinned item %s.", req.ItemID)
	}
	c.JSON(http.StatusOK, userdto.UpdateUserPinnedItemResponse{Message: message})
}

// ToggleFollow godoc
// @Summary Toggle Follow Status
// @Description Follows or unfollows the target user for the currently authenticated user.
// @Tags users, relationships
// @Produce json
// @Param target_user_id path string true "The UUID of the user to follow or unfollow"
// @Security BearerAuth
// @Success 200 {object} userdto.ToggleFollowResponse "Returns the current follow state after the toggle"
// @Failure 400 {object} map[string]string "error": "Invalid target user ID format" or gRPC InvalidArgument
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 404 {object} map[string]string "error": "Target user not found" // From gRPC NotFound
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/{target_user_id}/toggle-follow [post]
func (h *UserHandler) ToggleFollow(c *gin.Context) {
	// 1. Get Authenticated User ID (Follower)
	followerIDRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: User ID not found in context"})
		return
	}
	followerID, ok := followerIDRaw.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error: User ID has unexpected type"})
		return
	}

	// 2. Get Target User ID (Following)
	followingID := c.Param("target_user_id")
	if followingID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Target user ID path parameter is required"})
		return
	}

	// Prevent self-follow
	if followerID == followingID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot follow yourself"})
		return
	}

	// 3. Construct gRPC Request
	grpcReq := &userpb.ToggleFollowRequest{
		FollowerId:  followerID,
		FollowingId: followingID,
	}

	// 4. Call gRPC Client
	res, err := h.userClient.ToggleFollow(c.Request.Context(), grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.InvalidArgument:
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.NotFound:
				// Could be follower or following user not found
				c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
			case codes.Unauthenticated: // Should be caught by middleware
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable"})
			default:
				fmt.Printf("ToggleFollow failed with unexpected gRPC error: %v\n", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred communicating with the user service"})
			}
		} else {
			fmt.Printf("ToggleFollow failed: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred"})
		}
		return
	}

	// 5. Return Success Response
	c.JSON(http.StatusOK, userdto.ToggleFollowResponse{IsFollowing: res.IsFollowing})
}

// ToggleBlock godoc
// @Summary Toggle Block Status
// @Description Blocks or unblocks the target user for the currently authenticated user.
// @Tags users, relationships
// @Produce json
// @Param target_user_id path string true "The UUID of the user to block or unblock"
// @Security BearerAuth
// @Success 200 {object} userdto.ToggleBlockResponse "Returns the current block state after the toggle"
// @Failure 400 {object} map[string]string "error": "Invalid target user ID format" or gRPC InvalidArgument
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 404 {object} map[string]string "error": "Target user not found" // From gRPC NotFound
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/{target_user_id}/toggle-block [post]
func (h *UserHandler) ToggleBlock(c *gin.Context) {
	// 1. Get Authenticated User ID (Blocker)
	blockerIDRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: User ID not found in context"})
		return
	}
	blockerID, ok := blockerIDRaw.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error: User ID has unexpected type"})
		return
	}

	// 2. Get Target User ID (Blocked)
	blockedUserID := c.Param("target_user_id")
	if blockedUserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Target user ID path parameter is required"})
		return
	}

	// Prevent self-block
	if blockerID == blockedUserID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot block yourself"})
		return
	}

	// 3. Construct gRPC Request
	grpcReq := &userpb.ToggleBlockRequest{
		BlockerId:     blockerID,
		BlockedUserId: blockedUserID,
	}

	// 4. Call gRPC Client
	res, err := h.userClient.ToggleBlock(c.Request.Context(), grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.InvalidArgument:
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.NotFound:
				// Could be blocker or blocked user not found
				c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
			case codes.Unauthenticated: // Should be caught by middleware
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable"})
			default:
				fmt.Printf("ToggleBlock failed with unexpected gRPC error: %v\n", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred communicating with the user service"})
			}
		} else {
			fmt.Printf("ToggleBlock failed: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred"})
		}
		return
	}

	// 5. Return Success Response
	c.JSON(http.StatusOK, userdto.ToggleBlockResponse{IsBlocking: res.IsBlocking})
}

// ReportUser godoc
// @Summary Report a User
// @Description Submits a report against the target user by the currently authenticated user.
// @Tags users, moderation
// @Accept json
// @Produce json
// @Param target_user_id path string true "The UUID of the user to report"
// @Param reportRequest body userdto.ReportUserRequest true "Reason for reporting"
// @Security BearerAuth
// @Success 200 {object} userdto.ReportUserResponse "Indicates if the report was submitted successfully (actual processing is asynchronous)"
// @Failure 400 {object} map[string]string "error": "Invalid target user ID format", "Invalid request body", or gRPC InvalidArgument
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 404 {object} map[string]string "error": "Target user not found" // From gRPC NotFound
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/{target_user_id}/report [post]
func (h *UserHandler) ReportUser(c *gin.Context) {
	// 1. Get Authenticated User ID (Reporter)
	reporterIDRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: User ID not found in context"})
		return
	}
	reporterID, ok := reporterIDRaw.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error: User ID has unexpected type"})
		return
	}

	// 2. Get Target User ID (Reported)
	reportedUserID := c.Param("target_user_id")
	if reportedUserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Target user ID path parameter is required"})
		return
	}

	// Prevent self-report
	if reporterID == reportedUserID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot report yourself"})
		return
	}

	// 3. Bind Request Body
	var req userdto.ReportUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	// 4. Construct gRPC Request
	grpcReq := &userpb.ReportUserRequest{
		ReporterId:     reporterID,
		ReportedUserId: reportedUserID,
		Reason:         req.Reason,
	}

	// 5. Call gRPC Client
	res, err := h.userClient.ReportUser(c.Request.Context(), grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.InvalidArgument:
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.NotFound:
				c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
			case codes.Unauthenticated: // Should be caught by middleware
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable"})
			case codes.Unimplemented: // If the service hasn't implemented it yet
				c.JSON(http.StatusNotImplemented, gin.H{"error": "Report functionality is not yet available"})
			default:
				fmt.Printf("ReportUser failed with unexpected gRPC error: %v\n", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred communicating with the user service"})
			}
		} else {
			fmt.Printf("ReportUser failed: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred"})
		}
		return
	}

	// 6. Return Success Response
	// Note: The gRPC response 'success' might indicate submission, not final processing.
	responseMessage := "Report submitted successfully."
	if !res.Success {
		// This case might occur if the service explicitly returns success=false for some reason
		// (e.g., duplicate report within a time window, though that might be an AlreadyExists error).
		responseMessage = "Report submission failed or was rejected by the service."
	}
	c.JSON(http.StatusOK, userdto.ReportUserResponse{Success: res.Success, Message: responseMessage})
}

// GetAllUsers godoc
// @Summary Get All Users
// @Description Retrieves a summary list of all users in the system.
// @Tags users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} userdto.GetAllUsersResponse "List of user summaries"
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/all [get]
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	// Construct gRPC request (it's empty for GetAllUsers)
	grpcReq := &userpb.GetAllUsersRequest{}

	// Call gRPC Client
	res, err := h.userClient.GetAllUsers(c.Request.Context(), grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.Unauthenticated: // Should be caught by middleware
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable"})
			default:
				fmt.Printf("GetAllUsers failed with unexpected gRPC error: %v\n", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred communicating with the user service"})
			}
		} else {
			fmt.Printf("GetAllUsers failed: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred"})
		}
		return
	}

	// Map gRPC response to DTO
	usersDTO := make([]*userdto.UserSummaryDTO, 0, len(res.Users))
	for _, userProto := range res.Users {
		usersDTO = append(usersDTO, &userdto.UserSummaryDTO{
			UserID:          userProto.Id,
			Name:            userProto.Name,
			Username:        userProto.Username,
			IsVerified:      userProto.IsVerified,
			ProfileImageURL: userProto.ProfileImageUrl,
		})
	}

	responseDTO := userdto.GetAllUsersResponse{
		Users: usersDTO,
	}

	c.JSON(http.StatusOK, responseDTO)
}

// --- Settings and Toggle Handlers ---

// GetUserSettings godoc
// @Summary Get Current User Settings
// @Description Retrieves the settings for the currently authenticated user.
// @Tags users, settings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} userdto.GetUserSettingsResponse
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/me/settings [get]
func (h *UserHandler) GetUserSettings(c *gin.Context) {
	// 1. Get Authenticated User ID
	userIDRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: User ID not found in context"})
		return
	}
	userID, ok := userIDRaw.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error: User ID has unexpected type"})
		return
	}

	// 2. Construct gRPC Request
	grpcReq := &userpb.GetUserSettingsRequest{
		UserId: userID,
	}

	// 3. Call gRPC Client
	res, err := h.userClient.GetUserSettings(c.Request.Context(), grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.NotFound: // User not found (shouldn't happen for authenticated user)
				c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			case codes.InvalidArgument:
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()}) // e.g., invalid user ID format
			case codes.Unauthenticated: // Should be caught by middleware
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable"})
			default:
				fmt.Printf("GetUserSettings failed with unexpected gRPC error: %v\n", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred communicating with the user service"})
			}
		} else {
			fmt.Printf("GetUserSettings failed: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred"})
		}
		return
	}

	// 4. Map gRPC response to DTO
	settingsDTO := userdto.UserSettingsDTO{
		IsPrivate:         res.Settings.IsPrivate,
		DisplayFontSize:   res.Settings.DisplayFontSize,
		DisplayFontColor:  res.Settings.DisplayFontColor,
		IsActive:          res.Settings.IsActive,
		NotifyOnLike:      res.Settings.NotifyOnLike,
		NotifyOnRepost:    res.Settings.NotifyOnRepost,
		NotifyOnFollow:    res.Settings.NotifyOnFollow,
		NotifyOnMention:   res.Settings.NotifyOnMention,
		NotifyOnCommunity: res.Settings.NotifyOnCommunity,
	}

	c.JSON(http.StatusOK, userdto.GetUserSettingsResponse{Settings: settingsDTO})
}

// --- Generic Toggle Handler Helper ---
// Reduces repetition for simple toggle endpoints
func (h *UserHandler) handleToggle(
	c *gin.Context,
	endpointName string,
	grpcCall func(ctx context.Context, req interface{}) (interface{}, error), // Function to call the specific gRPC client method
	reqBuilder func(userID string) interface{}, // Function to build the gRPC request
	respMapper func(grpcResp interface{}) interface{}, // Function to map gRPC response to HTTP DTO
) {
	// 1. Get Authenticated User ID
	userIDRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: User ID not found in context"})
		return
	}
	userID, ok := userIDRaw.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error: User ID has unexpected type"})
		return
	}

	// 2. Construct gRPC Request using the builder
	grpcReq := reqBuilder(userID)

	// 3. Call gRPC Client using the provided function
	grpcResp, err := grpcCall(c.Request.Context(), grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.NotFound: // User not found (shouldn't happen for authenticated user)
				c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			case codes.InvalidArgument:
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.Unauthenticated: // Should be caught by middleware
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable"})
			default:
				fmt.Printf("%s failed with unexpected gRPC error: %v\n", endpointName, err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred communicating with the user service"})
			}
		} else {
			fmt.Printf("%s failed: %v\n", endpointName, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred"})
		}
		return
	}

	// 4. Map gRPC response to HTTP DTO using the mapper
	httpResp := respMapper(grpcResp)

	// 5. Return Success Response
	c.JSON(http.StatusOK, httpResp)
}

// --- Specific Toggle Handlers using the Helper ---

// ToggleNotifyOnLike godoc
// @Summary Toggle 'Notify on Like' Setting
// @Description Toggles the notification setting for likes for the current user.
// @Tags users, settings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} userdto.ToggleNotifyOnLikeResponse
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/me/settings/notify/like [patch]
func (h *UserHandler) ToggleNotifyOnLike(c *gin.Context) {
	h.handleToggle(c, "ToggleNotifyOnLike",
		func(ctx context.Context, req interface{}) (interface{}, error) {
			return h.userClient.ToggleNotifyOnLike(ctx, req.(*userpb.ToggleNotifyOnLikeRequest))
		},
		func(userID string) interface{} {
			return &userpb.ToggleNotifyOnLikeRequest{UserId: userID}
		},
		func(grpcResp interface{}) interface{} {
			resp := grpcResp.(*userpb.ToggleNotifyOnLikeResponse)
			return userdto.ToggleNotifyOnLikeResponse{IsEnabled: resp.IsEnabled}
		},
	)
}

// ToggleNotifyOnRepost godoc
// @Summary Toggle 'Notify on Repost' Setting
// @Description Toggles the notification setting for reposts for the current user.
// @Tags users, settings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} userdto.ToggleNotifyOnRepostResponse
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/me/settings/notify/repost [patch]
func (h *UserHandler) ToggleNotifyOnRepost(c *gin.Context) {
	h.handleToggle(c, "ToggleNotifyOnRepost",
		func(ctx context.Context, req interface{}) (interface{}, error) {
			return h.userClient.ToggleNotifyOnRepost(ctx, req.(*userpb.ToggleNotifyOnRepostRequest))
		},
		func(userID string) interface{} {
			return &userpb.ToggleNotifyOnRepostRequest{UserId: userID}
		},
		func(grpcResp interface{}) interface{} {
			resp := grpcResp.(*userpb.ToggleNotifyOnRepostResponse)
			return userdto.ToggleNotifyOnRepostResponse{IsEnabled: resp.IsEnabled}
		},
	)
}

// ToggleNotifyOnFollow godoc
// @Summary Toggle 'Notify on Follow' Setting
// @Description Toggles the notification setting for follows for the current user.
// @Tags users, settings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} userdto.ToggleNotifyOnFollowResponse
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/me/settings/notify/follow [patch]
func (h *UserHandler) ToggleNotifyOnFollow(c *gin.Context) {
	h.handleToggle(c, "ToggleNotifyOnFollow",
		func(ctx context.Context, req interface{}) (interface{}, error) {
			return h.userClient.ToggleNotifyOnFollow(ctx, req.(*userpb.ToggleNotifyOnFollowRequest))
		},
		func(userID string) interface{} {
			return &userpb.ToggleNotifyOnFollowRequest{UserId: userID}
		},
		func(grpcResp interface{}) interface{} {
			resp := grpcResp.(*userpb.ToggleNotifyOnFollowResponse)
			return userdto.ToggleNotifyOnFollowResponse{IsEnabled: resp.IsEnabled}
		},
	)
}

// ToggleNotifyOnMention godoc
// @Summary Toggle 'Notify on Mention' Setting
// @Description Toggles the notification setting for mentions for the current user.
// @Tags users, settings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} userdto.ToggleNotifyOnMentionResponse
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/me/settings/notify/mention [patch]
func (h *UserHandler) ToggleNotifyOnMention(c *gin.Context) {
	h.handleToggle(c, "ToggleNotifyOnMention",
		func(ctx context.Context, req interface{}) (interface{}, error) {
			return h.userClient.ToggleNotifyOnMention(ctx, req.(*userpb.ToggleNotifyOnMentionRequest))
		},
		func(userID string) interface{} {
			return &userpb.ToggleNotifyOnMentionRequest{UserId: userID}
		},
		func(grpcResp interface{}) interface{} {
			resp := grpcResp.(*userpb.ToggleNotifyOnMentionResponse)
			return userdto.ToggleNotifyOnMentionResponse{IsEnabled: resp.IsEnabled}
		},
	)
}

// ToggleNotifyOnCommunity godoc
// @Summary Toggle 'Notify on Community' Setting
// @Description Toggles the notification setting for community events for the current user.
// @Tags users, settings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} userdto.ToggleNotifyOnCommunityResponse
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/me/settings/notify/community [patch]
func (h *UserHandler) ToggleNotifyOnCommunity(c *gin.Context) {
	h.handleToggle(c, "ToggleNotifyOnCommunity",
		func(ctx context.Context, req interface{}) (interface{}, error) {
			return h.userClient.ToggleNotifyOnCommunity(ctx, req.(*userpb.ToggleNotifyOnCommunityRequest))
		},
		func(userID string) interface{} {
			return &userpb.ToggleNotifyOnCommunityRequest{UserId: userID}
		},
		func(grpcResp interface{}) interface{} {
			resp := grpcResp.(*userpb.ToggleNotifyOnCommunityResponse)
			return userdto.ToggleNotifyOnCommunityResponse{IsEnabled: resp.IsEnabled}
		},
	)
}

// ToggleAccountActivation godoc
// @Summary Toggle Account Activation Status
// @Description Toggles the active status of the current user's account.
// @Tags users, settings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} userdto.ToggleAccountActivationResponse
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/me/settings/activation [patch]
func (h *UserHandler) ToggleAccountActivation(c *gin.Context) {
	h.handleToggle(c, "ToggleAccountActivation",
		func(ctx context.Context, req interface{}) (interface{}, error) {
			return h.userClient.ToggleAccountActivation(ctx, req.(*userpb.ToggleAccountActivationRequest))
		},
		func(userID string) interface{} {
			return &userpb.ToggleAccountActivationRequest{UserId: userID}
		},
		func(grpcResp interface{}) interface{} {
			resp := grpcResp.(*userpb.ToggleAccountActivationResponse)
			return userdto.ToggleAccountActivationResponse{IsActive: resp.IsActive}
		},
	)
}

// ToggleAccountPrivacy godoc
// @Summary Toggle Account Privacy Setting
// @Description Toggles the privacy setting (public/private) of the current user's account.
// @Tags users, settings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} userdto.ToggleAccountPrivacyResponse
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/me/settings/privacy [patch]
func (h *UserHandler) ToggleAccountPrivacy(c *gin.Context) {
	h.handleToggle(c, "ToggleAccountPrivacy",
		func(ctx context.Context, req interface{}) (interface{}, error) {
			return h.userClient.ToggleAccountPrivacy(ctx, req.(*userpb.ToggleAccountPrivacyRequest))
		},
		func(userID string) interface{} {
			return &userpb.ToggleAccountPrivacyRequest{UserId: userID}
		},
		func(grpcResp interface{}) interface{} {
			resp := grpcResp.(*userpb.ToggleAccountPrivacyResponse)
			return userdto.ToggleAccountPrivacyResponse{IsPrivate: resp.IsPrivate}
		},
	)
}

// CreatePremiumRequestHandler godoc
// @Summary Create a new premium request
// @Description Allows an authenticated user to submit a request to become a premium user.
// @Tags users, premium
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param identity_card_number formData int  true  "Identity Card Number"
// @Param reason               formData string true  "Reason for requesting premium"
// @Param face_image           formData file true  "Face Image for verification"
// @Success 201 {object} userdto.CreatePremiumRequestResponseDTO "Premium request created successfully"
// @Failure 400 {object} map[string]string "error": "Invalid request payload, missing fields, or gRPC InvalidArgument"
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error (e.g., image upload failed)"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/me/premium/request [post]
func (h *UserHandler) CreatePremiumRequestHandler(c *gin.Context) {
	userIDRaw, exists := c.Get("user_id") // Assuming "user_id" is set by AuthMiddleware
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: User ID not found in context"})
		return
	}
	userID, ok := userIDRaw.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error: User ID has unexpected type"})
		return
	}

	req, err := userdto.ParseCreatePremiumRequest(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload: " + err.Error()})
		return
	}

	if req.FaceImage == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Face image is required"})
		return
	}

	// Use utils.UploadImageToSupabase similar to RegisterUser
	faceImageURL, err := utils.UploadImageToSupabase(req.FaceImage, "premium_requests/"+userID+"_"+req.FaceImage.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload face image: " + err.Error()})
		return
	}

	grpcReq := &userpb.CreatePremiumRequestRequest{
		UserId:             userID,
		IdentityCardNumber: int32(req.IdentityCardNumber),
		Reason:             req.Reason,
		FaceImageUrl:       faceImageURL,
	}

	grpcRes, err := h.userClient.CreatePremiumRequest(c.Request.Context(), grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.InvalidArgument:
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.NotFound: // e.g., if the user_id is somehow invalid at the service level
				c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
			case codes.AlreadyExists: // If a similar pending request exists, for example
				c.JSON(http.StatusConflict, gin.H{"error": st.Message()})
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable"})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred communicating with the user service: " + st.Message()})
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create premium request: " + err.Error()})
		}
		return
	}

	response := userdto.CreatePremiumRequestResponseDTO{
		PremiumRequest: userdto.PremiumRequestInfoDTO{
			ID:                 grpcRes.PremiumRequest.Id,
			UserID:             grpcRes.PremiumRequest.UserId,
			IdentityCardNumber: grpcRes.PremiumRequest.IdentityCardNumber,
			Reason:             grpcRes.PremiumRequest.Reason,
			FaceImageURL:       grpcRes.PremiumRequest.FaceImageUrl,
			Status:             grpcRes.PremiumRequest.Status,
			CreatedAt:          grpcRes.PremiumRequest.CreatedAt.AsTime(),
			UpdatedAt:          grpcRes.PremiumRequest.UpdatedAt.AsTime(),
		},
	}
	if grpcRes.PremiumRequest.ApproveAt != nil {
		approveAtTime := grpcRes.PremiumRequest.ApproveAt.AsTime()
		response.PremiumRequest.ApproveAt = &approveAtTime
	}

	c.JSON(http.StatusCreated, response)
}

func (h *UserHandler) GetBlockedUserSummaries(ctx context.Context, req *userpb.GetBlockedUserSummariesRequest) (*userpb.GetBlockedUserSummariesResponse, error) {
	logger := logging.GetLogger().Named("GetBlockedUserSummariesHandler")
	logger.Debug("Handler called", zap.String("userID", req.GetUserId()))

	if req.GetUserId() == "" {
		logger.Error("UserID is required")
		return nil, status.Errorf(codes.InvalidArgument, "UserID is required")
	}

	resp, err := h.userClient.GetBlockedUserSummaries(ctx, req)
	if err != nil {
		logger.Error("Failed to get blocked user summaries via client", zap.Error(err), zap.String("userID", req.GetUserId()))
		return nil, err
	}

	logger.Info("Successfully retrieved blocked user summaries", zap.Int("count", len(resp.GetBlockedUsers())), zap.String("userID", req.GetUserId()))
	return resp, nil
}

// GetBlockedUserSummariesAPI godoc
// @Summary Get Summaries of Blocked Users
// @Description Retrieves a list of user summaries for all users blocked by the currently authenticated user.
// @Tags users, relationships
// @Produce json
// @Security BearerAuth
// @Success 200 {object} userdto.GetBlockedUserSummariesResponseDTO "Successfully retrieved blocked user summaries"
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/me/blocked-users [get]
func (h *UserHandler) GetBlockedUserSummariesAPI(c *gin.Context) {
	logger := logging.GetLogger().Named("GetBlockedUserSummariesAPI")

	userIDRaw, exists := c.Get("user_id")
	if !exists {
		logger.Error("Unauthorized: User ID not found in context")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: User ID not found in context"})
		return
	}
	userID, ok := userIDRaw.(string)
	if !ok {
		logger.Error("Internal error: User ID has unexpected type", zap.Any("userIDRaw", userIDRaw))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error: User ID has unexpected type"})
		return
	}

	logger.Debug("API handler called", zap.String("userID", userID))

	grpcReq := &userpb.GetBlockedUserSummariesRequest{
		UserId: userID,
	}

	// Call the internal handler method that communicates with the gRPC client
	// This reuses the logic already defined, which calls h.userClient.GetBlockedUserSummaries
	grpcResp, err := h.GetBlockedUserSummaries(c.Request.Context(), grpcReq)
	if err != nil {
		// Error handling is already done by the gRPC client and the internal GetBlockedUserSummaries method
		// which should return appropriate gRPC status errors. We just need to map them to HTTP responses.
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.InvalidArgument:
				logger.Error("InvalidArgument error from service", zap.Error(err), zap.String("userID", userID))
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.Unauthenticated: // Should be caught by middleware, but good to handle
				logger.Error("Unauthenticated error from service", zap.Error(err), zap.String("userID", userID))
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			case codes.Unavailable:
				logger.Error("User service unavailable", zap.Error(err), zap.String("userID", userID))
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable"})
			default:
				logger.Error("Unexpected gRPC error from service", zap.Error(err), zap.String("userID", userID))
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred: " + st.Message()})
			}
		} else {
			logger.Error("Non-gRPC error from service call", zap.Error(err), zap.String("userID", userID))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred"})
		}
		return
	}

	// Map gRPC response to DTO
	blockedUsersDTO := make([]*userdto.UserSummaryDTO, 0, len(grpcResp.BlockedUsers))
	for _, summaryProto := range grpcResp.BlockedUsers {
		blockedUsersDTO = append(blockedUsersDTO, &userdto.UserSummaryDTO{
			UserID:          summaryProto.Id,
			Name:            summaryProto.Name,
			Username:        summaryProto.Username,
			ProfileImageURL: summaryProto.ProfileImageUrl,
			IsVerified:      summaryProto.IsVerified,
		})
	}

	responseDTO := userdto.GetBlockedUserSummariesResponseDTO{
		BlockedUsers: blockedUsersDTO,
	}

	logger.Info("Successfully retrieved and mapped blocked user summaries", zap.Int("count", len(blockedUsersDTO)), zap.String("userID", userID))
	c.JSON(http.StatusOK, responseDTO)
}

// GetSecurityQuestionByUserID godoc
// @Summary Get Security Question by User ID
// @Description Retrieves the security question for a given user ID. This is typically used in account recovery processes. The answer is not returned for security reasons.
// @Tags users, security
// @Produce json
// @Param user_id path string true "User ID"
// @Success 200 {object} userdto.GetSecurityQuestionByUserIdResponseDTO
// @Failure 400 {object} map[string]string "error": "User ID field is required" or "Invalid User ID format"
// @Failure 404 {object} map[string]string "error": "Security question not found for this user"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /{user_id}/security-question [get]
func (h *UserHandler) GetSecurityQuestionByUserID(c *gin.Context) {
	userID := c.Param("user_id")
	logger := logging.GetLogger().Named("GetSecurityQuestionByUserID")

	if userID == "" {
		logger.Error("User ID field is required")
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID field is required"})
		return
	}

	logger.Debug("Handler called", zap.String("userID", userID))

	grpcReq := &pbsecurity.GetSecurityQuestionByUserIdRequest{
		UserId: userID,
	}

	grpcResp, err := h.userClient.GetSecurityQuestionByUserID(c.Request.Context(), grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.NotFound:
				logger.Warn("Security question not found for user", zap.String("userID", userID), zap.Error(err))
				c.JSON(http.StatusNotFound, gin.H{"error": "Security question not found for this user"})
			case codes.InvalidArgument:
				logger.Error("InvalidArgument error from service", zap.Error(err), zap.String("userID", userID))
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.Unavailable:
				logger.Error("User service unavailable", zap.Error(err), zap.String("userID", userID))
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable"})
			default:
				logger.Error("Unexpected gRPC error from service", zap.Error(err), zap.String("userID", userID))
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred: " + st.Message()})
			}
		} else {
			logger.Error("Non-gRPC error from service call", zap.Error(err), zap.String("userID", userID))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred"})
		}
		return
	}

	if grpcResp.SecurityQuestion == nil {
		logger.Warn("Security question not found for user (nil response)", zap.String("userID", userID))
		c.JSON(http.StatusNotFound, gin.H{"error": "Security question not found for this user"})
		return
	}

	responseDTO := userdto.GetSecurityQuestionByUserIdResponseDTO{
		SecurityQuestion: userdto.SecurityQuestionDTO{
			ID:       grpcResp.SecurityQuestion.Id,
			UserID:   grpcResp.SecurityQuestion.UserId,
			Question: grpcResp.SecurityQuestion.Question,
			// Answer: grpcResp.SecurityQuestion.Answer,
			CreatedAt: grpcResp.SecurityQuestion.CreatedAt.AsTime(),
			UpdatedAt: grpcResp.SecurityQuestion.UpdatedAt.AsTime(),
		},
	}

	logger.Info("Successfully retrieved security question", zap.String("userID", userID), zap.String("questionID", responseDTO.SecurityQuestion.ID))
	c.JSON(http.StatusOK, responseDTO)
}

// VerifyEmail checks if an email already exists in the system.
// @Summary Check if email exists
// @Description Checks if a user account with the given email already exists.
// @Tags Users
// @Accept json
// @Produce json
// @Param email query string true "Email to check" Format(email)
// @Success 200 {object} userdto.VerifyEmailResponse "Email status"
// @Failure 400 {object} map[string]string "error": "Invalid request format or missing email"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Router /users/verify-email [get]
func (h *UserHandler) VerifyEmail(c *gin.Context) {
	logger := logging.GetLogger().Named("VerifyEmail")

	var req userdto.VerifyEmailRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format: " + err.Error()})
		return
	}

	grpcReq := &userpb.FindUserByEmailRequest{
		Email: req.Email,
	}

	user, err := h.userClient.FindUserByEmail(c.Request.Context(), grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.NotFound {
			c.JSON(http.StatusNotFound, userdto.VerifyEmailResponse{Exists: false, Message: "Email is not found"})
			return
		}
		// For other errors, return a 500
		logger.Error("Failed to find user by email", zap.Error(err), zap.String("email", req.Email))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify email"})
		return
	}

	if user.IsBanned {
		c.JSON(http.StatusForbidden, userdto.VerifyEmailResponse{Exists: true, Message: "User is banned"})
		return
	}

	// If no error, user was found
	c.JSON(http.StatusOK, userdto.VerifyEmailResponse{Exists: true, Message: "Email is valid", UserID: user.Id})
}

// VerifySecurityAnswer godoc
// @Summary Verify Security Question Answer
// @Description Verifies the answer to a user's security question, identified by their email.
// @Tags Users, Security
// @Accept json
// @Produce json
// @Param request body userdto.VerifySecurityAnswerRequestDTO true "User's email and their answer to the security question"
// @Success 200 {object} userdto.VerifySecurityAnswerResponseDTO "Verification result"
// @Failure 400 {object} map[string]string "error": "Invalid request format"
// @Failure 404 {object} map[string]string "error": "User not found with this email" or "Security question not found for this user"
// @Failure 500 {object} map[string]string "error": "Internal server error" or "Failed to verify answer"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/verify-security-answer [post]
func (h *UserHandler) VerifySecurityAnswer(c *gin.Context) {
	logger := logging.GetLogger().Named("VerifySecurityAnswer")

	var req userdto.VerifySecurityAnswerRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format: " + err.Error()})
		return
	}

	logger.With(zap.String("email", req.Email))
	logger.Debug("VerifySecurityAnswer handler called")

	// 1. Find the user by email to get their UserID
	grpcFindUserReq := &userpb.FindUserByEmailRequest{
		Email: req.Email,
	}
	grpcFindUserResp, err := h.userClient.FindUserByEmail(c.Request.Context(), grpcFindUserReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.NotFound:
				logger.Warn("User not found by email during security answer verification")
				c.JSON(http.StatusNotFound, gin.H{"error": "User not found with this email"})
			case codes.InvalidArgument:
				logger.Error("InvalidArgument error from FindUserByEmail service", zap.Error(err))
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid email format: " + st.Message()})
			case codes.Unavailable:
				logger.Error("User service unavailable for FindUserByEmail", zap.Error(err))
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable"})
			default:
				logger.Error("Unexpected gRPC error from FindUserByEmail service", zap.Error(err))
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred while finding user: " + st.Message()})
			}
		} else {
			logger.Error("Non-gRPC error from FindUserByEmail service call", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred while finding user"})
		}
		return
	}

	if grpcFindUserResp == nil {
		logger.Warn("User not found by email (nil response) during security answer verification")
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found with this email"})
		return
	}
	userID := grpcFindUserResp.Id
	logger = logger.With(zap.String("userID", userID)) // Add userID to logger now that we have it

	// 2. Get the security question from the user-service using the retrieved UserID
	// This assumes the user-service returns THE security question for the user.
	grpcGetQuestionReq := &pbsecurity.GetSecurityQuestionByUserIdRequest{
		UserId: userID,
	}

	grpcGetQuestionResp, err := h.userClient.GetSecurityQuestionByUserID(c.Request.Context(), grpcGetQuestionReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.NotFound:
				logger.Warn("Security question not found for user during answer verification")
				c.JSON(http.StatusNotFound, gin.H{"error": "Security question not found for this user"})
			case codes.InvalidArgument:
				logger.Error("InvalidArgument error from GetSecurityQuestionByUserID service", zap.Error(err))
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user identifier for security question: " + st.Message()})
			case codes.Unavailable:
				logger.Error("User service unavailable for GetSecurityQuestionByUserID", zap.Error(err))
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable"})
			default:
				logger.Error("Unexpected gRPC error from GetSecurityQuestionByUserID service", zap.Error(err))
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred while fetching security question: " + st.Message()})
			}
		} else {
			logger.Error("Non-gRPC error from GetSecurityQuestionByUserID service call", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred while fetching security question"})
		}
		return
	}

	if grpcGetQuestionResp.SecurityQuestion == nil {
		logger.Warn("Security question response was nil for user")
		c.JSON(http.StatusNotFound, gin.H{"error": "Security question not found for this user"})
		return
	}

	// QuestionID is now implicitly the ID of the question returned by GetSecurityQuestionByUserID.
	// No need to compare grpcGetQuestionResp.SecurityQuestion.Id with a req.QuestionID.
	logger = logger.With(zap.String("retrievedQuestionID", grpcGetQuestionResp.SecurityQuestion.Id))

	// 3. Verify the answer (PLAIN TEXT COMPARISON)
	if grpcGetQuestionResp.SecurityQuestion.Answer == req.Answer {
		logger.Info("Security question answer verified successfully (plain text comparison)")
		c.JSON(http.StatusOK, userdto.VerifySecurityAnswerResponseDTO{
			Verified: true,
			Message:  "Security answer verified successfully.",
		})
	} else {
		logger.Warn("Incorrect security question answer provided (plain text comparison)")
		c.JSON(http.StatusOK, userdto.VerifySecurityAnswerResponseDTO{
			Verified: false,
			Message:  "Incorrect answer provided.",
		})
	}
}

// UpdatePassword godoc
// @Summary Update User Password
// @Description Allows a user to update their password using their email and new password.
// @Tags users, security
// @Accept json
// @Produce json
// @Param updatePasswordRequest body userdto.UpdatePasswordRequest true "Email and new password"
// @Success 200 {object} userdto.UpdatePasswordResponse "Password updated successfully"
// @Failure 400 {object} map[string]string "error": "Invalid request payload" or "Email and new password are required" or gRPC InvalidArgument
// @Failure 404 {object} map[string]string "error": "User not found with this email" // From gRPC NotFound
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/update-password [patch]
func (h *UserHandler) UpdatePassword(c *gin.Context) {
	logger := logging.GetLogger().Named("UpdatePasswordHandler_API")

	var req userdto.UpdatePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Failed to bind JSON request", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload: " + err.Error()})
		return
	}

	logger.Debug("Handler called", zap.String("email", req.Email))

	if req.Email == "" || req.NewPassword == "" {
		logger.Error("Email and new password are required")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email and new password are required"})
		return
	}

	grpcReq := &userpb.UpdatePasswordRequest{
		Email:       req.Email,
		NewPassword: req.NewPassword,
	}

	grpcResp, err := h.userClient.UpdatePassword(c.Request.Context(), grpcReq)
	if err != nil {
		logger.Error("gRPC call to UpdatePassword failed", zap.String("email", req.Email), zap.Error(err))
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.InvalidArgument:
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.NotFound:
				c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service unavailable: " + st.Message()})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update password: " + st.Message()})
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error while updating password"})
		}
		return
	}

	response := userdto.UpdatePasswordResponse{
		Success: grpcResp.Success,
		Message: grpcResp.Message,
	}

	logger.Info("Password updated successfully via API", zap.String("email", req.Email))
	c.JSON(http.StatusOK, response)
}

// GetAllUserDetails godoc
// @Summary Get All User Details
// @Description Retrieves a detailed list of all users in the system.
// @Tags users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} userdto.GetAllUserDetailsResponse "Detailed list of users"
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/all/details [get]
func (h *UserHandler) GetAllUserDetails(c *gin.Context) {
	logger := logging.GetLogger().Named("GetAllUserDetailsHandler")
	logger.Debug("Handler called")

	// Construct gRPC request (it's empty for GetAllUserDetails)
	grpcReq := &userpb.GetAllUserDetailsRequest{} // Assuming this request message exists in your user.proto

	// Call gRPC Client
	res, err := h.userClient.GetAllUserDetails(c.Request.Context(), grpcReq)
	if err != nil {
		logger.Error("gRPC call to GetAllUserDetails failed", zap.Error(err))
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable: " + st.Message()})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get all user details: " + st.Message()})
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred while getting all user details"})
		}
		return
	}

	// Map gRPC response to DTO
	usersDTO := make([]*userdto.UserDetailsDTO, 0, len(res.UserDetails))
	for _, userProto := range res.UserDetails { // Assuming res.Users is a slice of userpb.UserDetails
		usersDTO = append(usersDTO, &userdto.UserDetailsDTO{
			ID:                     userProto.Id,
			Name:                   userProto.Name,
			Username:               userProto.Username,
			Email:                  userProto.Email,
			ProfileImageURL:        userProto.ProfileImageUrl,
			IsVerified:             userProto.IsVerified,
			IsBanned:               userProto.IsBanned,
			SubscribedToNewsletter: userProto.SubscribedToNewsletter,
		})
	}

	responseDTO := userdto.GetAllUserDetailsResponse{
		Users: usersDTO,
	}

	logger.Info("Successfully retrieved all user details", zap.Int("count", len(usersDTO)))
	c.JSON(http.StatusOK, responseDTO)
}

// UpdateUserBan godoc
// @Summary Update User Ban Status (Admin)
// @Description Allows an admin to ban or unban a user.
// @Tags users, admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user_id path string true "User ID to ban/unban"
// @Param banRequest body userdto.UpdateUserBanRequestDTO true "Ban status"
// @Success 200 {object} userdto.UpdateUserBanResponseDTO "User ban status updated successfully"
// @Failure 400 {object} map[string]string "error": "Invalid request payload or user ID"
// @Failure 401 {object} map[string]string "error": "Unauthorized (not an admin)"
// @Failure 404 {object} map[string]string "error": "User not found"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /admin/users/{user_id}/ban [patch]
func (h *UserHandler) UpdateUserBan(c *gin.Context) {
	logger := logging.GetLogger().Named("UpdateUserBanHandler_API")

	userID := c.Param("user_id")
	if userID == "" {
		logger.Error("User ID path parameter is required")
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID path parameter is required"})
		return
	}

	var req userdto.UpdateUserBanRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Invalid request payload", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload: " + err.Error()})
		return
	}

	logger.Debug("Handler called", zap.String("userID", userID), zap.Bool("is_banned", req.IsBanned))

	grpcReq := &userpb.UpdateUserBanRequest{
		Id:       userID,
		IsBanned: req.IsBanned,
	}

	grpcResp, err := h.userClient.UpdateUserBan(c.Request.Context(), grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.InvalidArgument:
				logger.Error("gRPC InvalidArgument", zap.String("userID", userID), zap.Error(err))
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid argument: " + st.Message()})
			case codes.NotFound:
				logger.Error("gRPC NotFound", zap.String("userID", userID), zap.Error(err))
				c.JSON(http.StatusNotFound, gin.H{"error": "User not found: " + st.Message()})
			case codes.Unavailable:
				logger.Error("gRPC Unavailable for user service", zap.String("userID", userID), zap.Error(err))
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service unavailable: " + st.Message()})
			default:
				logger.Error("gRPC error", zap.String("userID", userID), zap.Error(err))
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user ban status: " + st.Message()})
			}
		} else {
			logger.Error("Non-gRPC error", zap.String("userID", userID), zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred: " + err.Error()})
		}
		return
	}

	response := userdto.UpdateUserBanResponseDTO{
		Success: grpcResp.Success,
		Message: grpcResp.Message,
	}

	logger.Info("User ban status updated successfully via API", zap.String("userID", userID), zap.Bool("is_banned", req.IsBanned))
	c.JSON(http.StatusOK, response)
}

// ApprovePremiumRequestHandler godoc
// @Summary Approve a premium request
// @Description Allows an admin to approve a premium request, which verifies the user account
// @Tags users, premium, admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body userdto.ApprovePremiumRequestRequest true "Premium request ID to approve"
// @Success 200 {object} userdto.ApprovePremiumRequestResponseDTO "Premium request approved successfully"
// @Failure 400 {object} map[string]string "error": "Invalid request payload or gRPC InvalidArgument"
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 403 {object} map[string]string "error": "Forbidden - User is not an admin"
// @Failure 404 {object} map[string]string "error": "Premium request not found"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/approve-premium [post]
func (h *UserHandler) ApprovePremiumRequestHandler(c *gin.Context) {
	var req userdto.ApprovePremiumRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload: " + err.Error()})
		return
	}

	userIDRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: User ID not found in context"})
		return
	}

	grpcReq := &userpb.ApprovePremiumRequestRequest{
		Id: req.RequestID,
	}

	ctx := metadata.AppendToOutgoingContext(c.Request.Context(), "user_id", userIDRaw.(string))
	grpcRes, err := h.userClient.ApprovePremiumRequest(ctx, grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.InvalidArgument:
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.NotFound:
				c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
			case codes.PermissionDenied:
				c.JSON(http.StatusForbidden, gin.H{"error": st.Message()})
			case codes.Unauthenticated:
				c.JSON(http.StatusUnauthorized, gin.H{"error": st.Message()})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to approve premium request: " + st.Message()})
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to approve premium request: " + err.Error()})
		}
		return
	}

	response := userdto.ApprovePremiumRequestResponseDTO{
		PremiumRequest: userdto.PremiumRequestInfoDTO{
			ID:                 grpcRes.PremiumRequest.Id,
			UserID:             grpcRes.PremiumRequest.UserId,
			IdentityCardNumber: grpcRes.PremiumRequest.IdentityCardNumber,
			Reason:             grpcRes.PremiumRequest.Reason,
			FaceImageURL:       grpcRes.PremiumRequest.FaceImageUrl,
			Status:             grpcRes.PremiumRequest.Status,
		},
	}

	c.JSON(http.StatusOK, response)
}

// RejectPremiumRequestHandler godoc
// @Summary Reject a premium request
// @Description Allows an admin to reject a premium request
// @Tags users, premium, admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body userdto.RejectPremiumRequestRequest true "Premium request ID to reject"
// @Success 200 {object} userdto.RejectPremiumRequestResponseDTO "Premium request rejected successfully"
// @Failure 400 {object} map[string]string "error": "Invalid request payload or gRPC InvalidArgument"
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 403 {object} map[string]string "error": "Forbidden - User is not an admin"
// @Failure 404 {object} map[string]string "error": "Premium request not found"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/reject-premium [post]
func (h *UserHandler) RejectPremiumRequestHandler(c *gin.Context) {
	var req userdto.RejectPremiumRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload: " + err.Error()})
		return
	}

	userIDRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: User ID not found in context"})
		return
	}

	grpcReq := &userpb.RejectPremiumRequestRequest{
		Id: req.RequestID,
	}

	ctx := metadata.AppendToOutgoingContext(c.Request.Context(), "user_id", userIDRaw.(string))
	grpcRes, err := h.userClient.RejectPremiumRequest(ctx, grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.InvalidArgument:
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.NotFound:
				c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
			case codes.PermissionDenied:
				c.JSON(http.StatusForbidden, gin.H{"error": st.Message()})
			case codes.Unauthenticated:
				c.JSON(http.StatusUnauthorized, gin.H{"error": st.Message()})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reject premium request: " + st.Message()})
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reject premium request: " + err.Error()})
		}
		return
	}

	response := userdto.RejectPremiumRequestResponseDTO{
		PremiumRequest: userdto.PremiumRequestInfoDTO{
			ID:                 grpcRes.PremiumRequest.Id,
			UserID:             grpcRes.PremiumRequest.UserId,
			IdentityCardNumber: grpcRes.PremiumRequest.IdentityCardNumber,
			Reason:             grpcRes.PremiumRequest.Reason,
			FaceImageURL:       grpcRes.PremiumRequest.FaceImageUrl,
			Status:             grpcRes.PremiumRequest.Status,
		},
	}

	c.JSON(http.StatusOK, response)
}

// GetAllPremiumRequestsHandler godoc
// @Summary Get all premium requests
// @Description Allows an admin to get all premium requests in the system
// @Tags users, premium, admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} userdto.GetPremiumRequestsResponseDTO "All premium requests"
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 403 {object} map[string]string "error": "Forbidden - User is not an admin"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /users/get-all-premium-requests [get]
func (h *UserHandler) GetAllPremiumRequestsHandler(c *gin.Context) {
	// Verify that the user is an admin through middleware
	userIDRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: User ID not found in context"})
		return
	}

	// Call the user service to get all premium requests
	grpcReq := &userpb.GetAllPremiumRequestsRequest{}

	// Add the user_id to the context so that the user service can verify admin privileges
	ctx := metadata.AppendToOutgoingContext(c.Request.Context(), "user_id", userIDRaw.(string))
	grpcRes, err := h.userClient.GetAllPremiumRequests(ctx, grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.PermissionDenied:
				c.JSON(http.StatusForbidden, gin.H{"error": st.Message()})
			case codes.Unauthenticated:
				c.JSON(http.StatusUnauthorized, gin.H{"error": st.Message()})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get premium requests: " + st.Message()})
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get premium requests: " + err.Error()})
		}
		return
	}

	// Convert gRPC response to DTO
	premiumRequests := make([]*userdto.PremiumRequestInfoDTO, 0, len(grpcRes.PremiumRequests))
	for _, pr := range grpcRes.PremiumRequests {
		premiumRequestDTO := &userdto.PremiumRequestInfoDTO{
			ID:                 pr.Id,
			UserID:             pr.UserId,
			IdentityCardNumber: int32(pr.IdentityCardNumber),
			Reason:             pr.Reason,
			FaceImageURL:       pr.FaceImageUrl,
			Status:             pr.Status,
			CreatedAt:          pr.CreatedAt.AsTime(),
		}

		if pr.ApproveAt != nil {
			approveAt := pr.ApproveAt.AsTime()
			premiumRequestDTO.ApproveAt = &approveAt
		}

		premiumRequests = append(premiumRequests, premiumRequestDTO)
	}

	response := userdto.GetPremiumRequestsResponseDTO{
		PremiumRequests: premiumRequests,
	}

	c.JSON(http.StatusOK, response)
}

// GetPremiumRequestsByStatusHandler godoc
// @Summary Get premium requests by status
// @Description Allows an admin to get premium requests filtered by status
// @Tags users, premium, admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param status query string true "Status to filter by (Pending, Approved, Rejected)"
// @Success 200 {object} userdto.GetPremiumRequestsResponseDTO "Premium requests filtered by status"
// @Failure 400 {object} map[string]string "error": "Invalid status"
// @Failure 401 {object} map[string]string "error": "Unauthorized"
// @Failure 403 {object} map[string]string "error": "Forbidden - User is not an admin"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
// @Router /admin/premium/requests/status [get]
func (h *UserHandler) GetPremiumRequestsByStatusHandler(c *gin.Context) {
	statusParam := c.Query("status")
	if statusParam == "" || (statusParam != "Pending" && statusParam != "Approved" && statusParam != "Rejected") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status parameter, must be one of: Pending, Approved, Rejected"})
		return
	}

	// Verify that the user is an admin through middleware
	userIDRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: User ID not found in context"})
		return
	}

	// Call the user service to get premium requests by status
	grpcReq := &userpb.GetPremiumRequestsByStatusRequest{
		Status: statusParam,
	}

	// Add the user_id to the context so that the user service can verify admin privileges
	ctx := metadata.AppendToOutgoingContext(c.Request.Context(), "user_id", userIDRaw.(string))
	grpcRes, err := h.userClient.GetPremiumRequestsByStatus(ctx, grpcReq)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.InvalidArgument:
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.PermissionDenied:
				c.JSON(http.StatusForbidden, gin.H{"error": st.Message()})
			case codes.Unauthenticated:
				c.JSON(http.StatusUnauthorized, gin.H{"error": st.Message()})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get premium requests: " + st.Message()})
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get premium requests: " + err.Error()})
		}
		return
	}

	// Convert gRPC response to DTO
	premiumRequests := make([]*userdto.PremiumRequestInfoDTO, 0, len(grpcRes.PremiumRequests))
	for _, pr := range grpcRes.PremiumRequests {
		premiumRequestDTO := &userdto.PremiumRequestInfoDTO{
			ID:                 pr.Id,
			UserID:             pr.UserId,
			IdentityCardNumber: int32(pr.IdentityCardNumber),
			Reason:             pr.Reason,
			FaceImageURL:       pr.FaceImageUrl,
			Status:             pr.Status,
			CreatedAt:          pr.CreatedAt.AsTime(),
		}

		if pr.ApproveAt != nil {
			approveAt := pr.ApproveAt.AsTime()
			premiumRequestDTO.ApproveAt = &approveAt
		}

		premiumRequests = append(premiumRequests, premiumRequestDTO)
	}

	response := userdto.GetPremiumRequestsResponseDTO{
		PremiumRequests: premiumRequests,
	}

	c.JSON(http.StatusOK, response)
}
