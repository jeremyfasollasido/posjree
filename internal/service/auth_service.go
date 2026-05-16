package service

import (
	"errors"
	"posjree/internal/model"
	"posjree/internal/repository"
	"posjree/pkg/utils"
	"time"

	"gorm.io/gorm"
)

type AuthService struct {
	userRepository repository.UserRepository
	db             *gorm.DB
}

func NewAuthService(userRepository repository.UserRepository, db *gorm.DB) *AuthService {
	return &AuthService{
		userRepository: userRepository,
		db:             db,
	}
}

func (s *AuthService) GenerateAndSaveOTP(tx *gorm.DB, companyID uint, email string) (string, error) {
	otpCode := utils.GenerateRandomOTP(4)
	otpRecord := model.VerificationOTP{
		CompanyID:  companyID,
		Identifier: email,
		OTPCode:    otpCode,
		ExpiresAt:  time.Now().Add(1 * time.Minute),
	}

	if err := tx.Create(&otpRecord).Error; err != nil {
		return "", err
	}
	return otpCode, nil
}

func (s *AuthService) VerifyOTP(identifier string, code string) error {
	user, err := s.userRepository.FindByUsername(identifier)

	if err != nil {
		return errors.New("User not found")
	}

	var otpRecord model.VerificationOTP
	err = s.db.Where("identifier = ? AND otp_code = ?", identifier, code).First(&otpRecord).Error
	if err != nil {
		return errors.New("Invalid OTP")
	}
	// OTP is valid, delete it after verification
	return s.db.Transaction(func(tx *gorm.DB) error {
		tx.Model(&model.User{}).Where("id = ?", user.ID).Update("is_verified", true)
		tx.Model(&model.Store{}).Where("id = ?", user.CompanyID).Update("is_active", true)
		tx.Delete(&otpRecord)
		return nil
	})
}

func (s *AuthService) Login(identifier string, password string) (string, error) {

	user, err := s.userRepository.FindByUsername(identifier)
	if err != nil {
		return "", err
	}

	if !user.IsEmailVerified && !user.IsPhoneVerified {
		return "", errors.New("Email or phone not verified")
	}

	if !utils.CheckPasswordHash(password, user.Password) {
		return "", errors.New("Invalid Password")
	}

	token, err := utils.GenerateJWT(user.ID, user.CompanyID, user.RoleID)
	if err != nil {
		return "", errors.New("Failed to generate token")
	}

	return token, nil
}
