package service

import (
	"posjree/internal/model"

	"gorm.io/gorm"
)

type MasterService struct {
	db *gorm.DB
}

type BinderByteLocation struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type BinderbyteResponse struct {
	Status  int                  `json:"status"`
	Message string               `json:"message"`
	Value   []BinderByteLocation `json:"value"`
}

func NewMasterService(db *gorm.DB) *MasterService {
	return &MasterService{db: db}
}

func (s *MasterService) GetBusinessTypes(search string) (map[string][]model.BusinessType, error) {
	var list []model.BusinessType
	query := s.db.Model(&model.BusinessType{})

	if search != "" {
		query = query.Where("type_name ILIKE ?", "%"+search+"%")
	}

	if err := query.Find(&list).Error; err != nil {
		return nil, err
	}

	grouped := make(map[string][]model.BusinessType)
	for _, item := range list {
		grouped[item.Sector] = append(grouped[item.Sector], item)
	}

	return grouped, nil
}

func (s *MasterService) SearchLocations(query string) ([]model.MasterLocation, error) {
	var locations []model.MasterLocation

	searchTerm := "%" + query + "%"

	err := s.db.Where("full_address ILIKE ?", searchTerm).
		Limit(10).
		Find(&locations).Error

	return locations, err
}
