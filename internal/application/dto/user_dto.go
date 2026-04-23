package dto

// UserResponse represents user information response
type UserResponse struct {
	UserID    int64  `json:"userId"`
	Email     string `json:"userAccount"`
	Nickname  string `json:"nickname"`
	Avatar    string `json:"avatar"`
}

// UpdateProfileRequest represents a profile update request
type UpdateProfileRequest struct {
	Nickname string `json:"nickname" binding:"omitempty,min=2,max=50,safe_string"`
	Avatar   string `json:"avatar" binding:"omitempty,url,max=500"`
}

// UpdateProfileResponse represents a profile update response
type UpdateProfileResponse struct {
	Message string `json:"message"`
}
