package service

import (
	"posjree/internal/dto"
	"posjree/internal/model"
	"posjree/internal/repository"
	"posjree/pkg/utils"

	"gorm.io/gorm"
)

type CompanyService struct {
	companyRepository   repository.CompanyRepository
	notificationService *NotificationService
	AuthService         *AuthService
	db                  *gorm.DB
}

func NewCompanyService(companyRepository repository.CompanyRepository, notificationService *NotificationService, AuthService *AuthService, db *gorm.DB) *CompanyService {
	return &CompanyService{
		companyRepository:   companyRepository,
		notificationService: notificationService,
		AuthService:         AuthService,
		db:                  db,
	}
}

func (s *CompanyService) RegisterNewBusiness(req dto.RegisterCompanyRequest) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		newCompany := model.Store{
			CompanyName:    req.CompanyName,
			BusinessTypeID: req.BusinessTypeID,
			BusinessDesc:   req.BusinessDesc,
			LocationCode:   req.LocationCode,
			AddressDetail:  req.AddressDetail,
			OwnerName:      req.OwnerName,
			OwnerEmail:     req.OwnerEmail,
			OwnerPhone:     req.OwnerPhone,
			AgreedToTerms:  req.AgreeedToTerms,
			IsActive:       false,
		}
		if err := tx.Create(&newCompany).Error; err != nil {
			return err
		}
		branch := model.Branch{
			CompanyID:    newCompany.ID,
			CompanyName:  "Main Branch" + newCompany.CompanyName,
			LocationCode: newCompany.LocationCode,
			IsHQ:         true,
		}
		if err := tx.Create(&branch).Error; err != nil {
			return err
		}

		hashPassword, _ := utils.HashPassword(req.Password)
		user := model.User{
			Username:  req.OwnerEmail,
			Password:  hashPassword,
			FullName:  req.OwnerName,
			CompanyID: newCompany.ID,
			BranchID:  &branch.ID,
			RoleID:    1, //Owner Role
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		otpCode, err := s.AuthService.GenerateAndSaveOTP(tx, newCompany.ID, req.OwnerEmail)
		if err != nil {
			return err
		}

		go s.notificationService.notifyOTP(req.OwnerEmail, req.OwnerPhone, otpCode)

		return nil
	})

}
