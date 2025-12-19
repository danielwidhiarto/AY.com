package main

// LoginRequest represents user login credentials
type LoginRequest struct {
	Email    string `json:"email" example:"john@example.com" binding:"required"`
	Password string `json:"password" example:"mypassword123" binding:"required"`
}

// LoginResponse represents successful login response
type LoginResponse struct {
	Message      string      `json:"message" example:"Login successful"`
	AccessToken  string      `json:"access_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	RefreshToken string      `json:"refresh_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	User         UserProfile `json:"user"`
}

// UserProfileResponse represents user profile data
type UserProfileResponse struct {
	User UserProfile `json:"user"`
}

// UserProfile represents detailed user information
type UserProfile struct {
	ID                  string `json:"id" example:"123"`
	Name                string `json:"name" example:"John Doe"`
	Username            string `json:"username" example:"johndoe"`
	Email               string `json:"email" example:"john@example.com"`
	Gender              string `json:"gender" example:"male"`
	DateOfBirth         string `json:"date_of_birth" example:"1990-01-01"`
	ProfilePictureURL   string `json:"profile_picture_url" example:"https://example.com/avatar.jpg"`
	BannerURL           string `json:"banner_url" example:"https://example.com/banner.jpg"`
	Bio                 string `json:"bio" example:"Software developer passionate about technology"`
	IsPrivate           bool   `json:"is_private" example:"false"`
	SubscribeNewsletter bool   `json:"subscribe_newsletter" example:"true"`
	JoinedAt            string `json:"joined_at" example:"2023-01-01T00:00:00Z"`
	Role                string `json:"role" example:"user"`
	IsBanned            bool   `json:"is_banned" example:"false"`
	IsVerified          bool   `json:"is_verified" example:"true"`
}

// UpdateProfileResponse represents profile update response
type UpdateProfileResponse struct {
	Message                     string `json:"message" example:"Profile updated successfully"`
	EmailChangedRequiresRelogin bool   `json:"email_changed_requires_relogin" example:"false"`
}

// MessageResponse represents simple success response
type MessageResponse struct {
	Message string `json:"message" example:"Operation completed successfully"`
}

// ErrorResponse represents error response
type ErrorResponse struct {
	Error string `json:"error" example:"Something went wrong"`
}
