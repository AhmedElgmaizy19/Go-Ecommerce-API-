package services

import (
	"errors"
	"time"

	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/config"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/dto"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/events"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/models"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/notifications"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/utils"
	"gorm.io/gorm"
)

type AuthService struct {
	db     *gorm.DB
	config *config.Config
	eventPublisher  events.EventPublisher
}

func NewAuthService(db *gorm.DB, config *config.Config,eventPublisher events.EventPublisher) *AuthService {
	return &AuthService{
		db:     db,
		config: config,
		eventPublisher: eventPublisher,
	}
}

func (s *AuthService) RegisterUser(req *dto.RegisterRequest) (*dto.AuthResponse, error) {
	var user models.User

	if err := s.db.Where("email = ?", req.Email).First(&user).Error; err == nil {
		return nil, errors.New("user already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("failed to check if user exists")
	}

	hashedPassword, err := utils.HashPassword(req.Password)

	if err != nil {
		return nil, err
	}

	user = models.User{
		Email:     req.Email,
		Password:  hashedPassword,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Phone:     req.Phone,
		Role:      models.UserRoleCustomer,
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, err
	}

	cart := models.Cart{
		UserID: user.ID,
	}

	if err := s.db.Create(&cart).Error; err != nil {
		return nil, err
	}

	return s.GenerateAuthResponse(&user)
}

func (s *AuthService) GenerateAuthResponse(user *models.User) (*dto.AuthResponse, error) {
	acsess, refresh, err := utils.GenerateTokenPair(&s.config.JWT, user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, err
	}


	refreshtTokenModel := models.RefreshToken{
		UserID:    user.ID,
		Token:     refresh,
		ExpiresAt: time.Now().Add(s.config.JWT.RefreshTokenExpires),
	}
	if err := s.db.Create(&refreshtTokenModel).Error; err != nil {
		return nil, err
	}

	err = s.eventPublisher.Publish(notifications.UserLoggedIn, user,map[string]string{})

	return &dto.AuthResponse{
		User: dto.UserResponse{
			ID:        user.ID,
			Email:     user.Email,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Phone:     user.Phone,
			Role:      string(user.Role),
			IsActive:  user.IsActive,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
		AccessToken:  acsess,
		RefreshToken: refresh,
	}, nil
}

func (s *AuthService) LoginUser(req *dto.LoginRequest) (*dto.AuthResponse, error) {
	var user models.User

	if err := s.db.Where("email = ? AND is_active = ?", req.Email, true).First(&user).Error; err != nil {
		return nil, errors.New("invalid credentials")
	}

	if !utils.CompareHashPassword(req.Password, user.Password) {
		return nil, errors.New("invalid credentials")
	}

	return s.GenerateAuthResponse(&user)
}


func (s *AuthService) RefreshToken(req *dto.RefreshTokenRequest) (*dto.AuthResponse, error) {
	claims , err := utils.ValidateToken(req.RefreshToken, s.config.JWT.Secret)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	var refreshToken models.RefreshToken

	if err := s.db.Where("token = ? AND expires_at > ?", req.RefreshToken, time.Now()).First(&refreshToken).Error; err != nil {
		return nil, errors.New("invalid refresh token")
	}
	
	var user models.User
	if err := s.db.First(&user,claims.UserID).Error; err != nil {
		return nil, errors.New("user not found")
	}
	s.db.Delete(&refreshToken)

	return s.GenerateAuthResponse(&user)

}

func (s *AuthService) LogoutUser (refreshToken string) error {
	var token models.RefreshToken
	return s.db.Where("token = ?", refreshToken).Delete(&token).Error
}