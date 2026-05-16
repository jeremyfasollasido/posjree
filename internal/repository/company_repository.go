package repository

import (
	"posjree/internal/model"

	"gorm.io/gorm"
)

type CompanyRepository interface {
	Create(company *model.Store) error
	GetByID(id uint) (*model.Store, error)
	GetAll() ([]model.Store, error)
	Update(company *model.Store) error
	Delete(id uint) error
}

type companyRepository struct {
	db *gorm.DB
}

func NewCompanyRepository(db *gorm.DB) CompanyRepository {
	return &companyRepository{db: db}
}

func (r *companyRepository) Create(company *model.Store) error {
	return r.db.Create(company).Error
}

func (r *companyRepository) GetByID(id uint) (*model.Store, error) {
	var company model.Store
	err := r.db.First(&company, id).Error
	if err != nil {
		return nil, err
	}
	return &company, nil
}

func (r *companyRepository) GetAll() ([]model.Store, error) {
	var companies []model.Store
	err := r.db.Find(&companies).Error
	if err != nil {
		return nil, err
	}
	return companies, nil
}

func (r *companyRepository) Update(company *model.Store) error {
	return r.db.Save(company).Error
}

func (r *companyRepository) Delete(id uint) error {
	return r.db.Delete(&model.Store{}, id).Error
}
