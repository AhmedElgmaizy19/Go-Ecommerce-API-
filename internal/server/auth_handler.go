package server

import (
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/dto"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/utils"
	"github.com/gin-gonic/gin"
)

// @Summary Register a new user
// @Description Create a new user account with email and password
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "User registration data"
// @Success 201 {object} utils.Response{data=dto.AuthResponse} "User registered successfully"
// @Failure 400 {object} utils.Response "Invalid request data or user already exists"
// @Router /auth/register [post]
func (s *Server) register(c *gin.Context) {
	var req dto.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "invalid Request response", err)
		return
	}

	authResponse, err := s.authService.RegisterUser(&req)
	if err != nil {
		utils.BadRequestResponse(c, "failed to register user", err)
		return
	}

	utils.CreatedResponse(c, "user registered successfully", authResponse)

}

// @Summary User login
// @Description Authenticate user with email and password
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "User login credentials"
// @Success 200 {object} utils.Response{data=dto.AuthResponse} "Login successful"
// @Failure 401 {object} utils.Response "Invalid credentials"
// @Router /auth/login [post]
func (s *Server) login(c *gin.Context) {
	var req dto.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "invalid Request response", err)
		return
	}

	authResponse, err := s.authService.LoginUser(&req)
	if err != nil {
		utils.BadRequestResponse(c, "failed to login user", err)
		return
	}

	utils.SuccessResponse(c, "user logged in successfully", authResponse)

}

// @Summary Refresh access token
// @Description Get a new access token using refresh token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.RefreshTokenRequest true "Refresh token"
// @Success 200 {object} utils.Response{data=dto.AuthResponse} "Token refreshed successfully"
// @Failure 401 {object} utils.Response "Invalid refresh token"
// @Router /auth/refresh [post]
func (s *Server) refreshToken(c *gin.Context) {
	var req dto.RefreshTokenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "invalid Request response", err)
		return
	}

	RefreshResponse, err := s.authService.RefreshToken(&req)
	if err != nil {
		utils.BadRequestResponse(c, "failed to refresh token", err)
		return
	}

	utils.SuccessResponse(c, "token refreshed successfully", RefreshResponse)
}

// @Summary User logout
// @Description Invalidate refresh token and logout user
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.RefreshTokenRequest true "Refresh token to invalidate"
// @Success 200 {object} utils.Response "Logout successful"
// @Failure 400 {object} utils.Response "Invalid request data"
// @Router /auth/logout [post]
func (s *Server) logout(c *gin.Context) {
	var req dto.RefreshTokenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "invalid Request body", err)
		return
	}

	err := s.authService.LogoutUser(req.RefreshToken)
	if err != nil {
		utils.BadRequestResponse(c, "failed to logout user", err)
		return
	}

	utils.SuccessResponse(c, "user logged out successfully", nil)
}

// @Summary Get user profile
// @Description Get current authenticated user's profile information
// @Tags User
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.Response{data=dto.UserResponse} "Profile retrieved successfully"
// @Failure 401 {object} utils.Response "Unauthorized"
// @Failure 404 {object} utils.Response "User not found"
// @Router /users/profile [get]
func (s *Server) GetProfile(c *gin.Context) {
	userId := c.GetUint("user_id")

	user, err := s.userService.GetProfile(userId)
	if err != nil {
		utils.NotFoundResponse(c, "failed to get user profile")
		return
	}

	utils.SuccessResponse(c, "user profile fetched successfully", user)
}

// @Summary Update user profile
// @Description Update current authenticated user's profile information
// @Tags User
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdateProfileRequest true "Profile update data"
// @Success 200 {object} utils.Response{data=dto.UserResponse} "Profile updated successfully"
// @Failure 400 {object} utils.Response "Invalid request data"
// @Failure 401 {object} utils.Response "Unauthorized"
// @Router /users/profile [put]
func (s *Server) UpdateProfile(c *gin.Context) {
	userId := c.GetUint("user_id")

	var req *dto.UpdateProfileRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "invalid Request body", err)
		return
	}

	user, err := s.userService.UpdateProfile(userId, req)
	if err != nil {
		utils.NotFoundResponse(c, "failed to update user profile")
		return
	}

	utils.SuccessResponse(c, "user profile updated successfully", user)
}
