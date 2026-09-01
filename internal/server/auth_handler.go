package server

import (
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/dto"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/services"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/utils"
	"github.com/gin-gonic/gin"
)



func (s *Server) register(c *gin.Context) {
	var req dto.RegisterRequest
	
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c,"invalid Request response",err)
		return
	}

	authServices := services.NewAuthService(s.db, s.config)
	authResponse, err := authServices.RegisterUser(&req)
	if err != nil {
		utils.BadRequestResponse(c,"failed to register user",err)
		return
	}

	utils.CreatedResponse(c,"user registered successfully",authResponse)

	
}

func (s *Server) login(c *gin.Context) {
	var req  dto.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c,"invalid Request response",err)
		return
	}

	authServices := services.NewAuthService(s.db, s.config)
	authResponse, err := authServices.LoginUser(&req)
	if err != nil {
		utils.BadRequestResponse(c,"failed to login user",err)
		return
	}

	utils.SuccessResponse(c,"user logged in successfully",authResponse)


}


func (s *Server) refreshToken(c *gin.Context) {
	var req dto.RefreshTokenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c,"invalid Request response",err)
		return
	}

	authServices := services.NewAuthService(s.db, s.config)
	RefreshResponse, err := authServices.RefreshToken(&req)
	if err != nil {
		utils.BadRequestResponse(c,"failed to refresh token",err)
		return
	}

	utils.SuccessResponse(c,"token refreshed successfully",RefreshResponse)
}


func (s *Server) logout(c *gin.Context) {
	var req dto.RefreshTokenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c,"invalid Request body",err)
		return
	}

	authServices := services.NewAuthService(s.db, s.config)
	err := authServices.LogoutUser(req.RefreshToken)
	if err != nil {
		utils.BadRequestResponse(c,"failed to logout user",err)
		return
	}

	utils.SuccessResponse(c,"user logged out successfully",nil)
}


func (s *Server) GetProfile(c *gin.Context) {
	userId := c.GetUint("userID")

	userService := services.NewUserService(s.db)
	user, err := userService.GetProfile(userId)
	if err != nil {
		utils.NotFoundResponse(c, "failed to get user profile")
		return
	}

	utils.SuccessResponse(c, "user profile fetched successfully", user)
}


func (s *Server) UpdateProfile(c *gin.Context) {
	userId := c.GetUint("userID")

	var req *dto.UpdateProfileRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c,"invalid Request body",err)
		return
	}

	userService := services.NewUserService(s.db)
	user, err := userService.UpdateProfile(userId, req)
	if err != nil {
		utils.NotFoundResponse(c, "failed to update user profile")
		return
	}

	utils.SuccessResponse(c, "user profile updated successfully", user)
}