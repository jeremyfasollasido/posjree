package model

import "gorm.io/gorm"

type Region struct {
	gorm.Model
	Name        string `gorm:"unique;not null" json:"name"`
	Description string `json:"description"`
	Area        []Area `gorm:"foreignKey:RegionID" json:"area"` // One-to-many relationship with Area
	RegionCode  string `gorm:"type:varchar(10);unique;not null" json:"region_code"`
}

type Area struct {
	gorm.Model
	Name        string   `gorm:"unique;not null" json:"name"`
	Description string   `json:"description"`
	RegionID    uint     `gorm:"not null" json:"region_id"`         // Foreign key to Region
	Branches    []Branch `gorm:"foreignKey:AreaID" json:"branches"` // One-to-many relationship with Branch
	AreaCode    string   `gorm:"type:varchar(10);unique;not null" json:"area_code"`
}

type Branch struct {
	gorm.Model
	CompanyID    uint   `gorm:"not null" json:"company_id"` // Foreign key to Company
	CompanyName  string `json:"company_name"`
	LocationCode string `json:"location_code" binding:"required"`
	Name         string `gorm:"not null" json:"name"`
	Description  string `json:"description"`
	RegionID     *uint  `json:"region_id"` // Foreign key to Region
	AreaID       *uint  `json:"area_id"`   // Foreign key to Area
	Address      string `gorm:"type:varchar(255)" json:"address"`
	BranchCode   string `gorm:"type:varchar(10);unique;not null" json:"branch_code"`
	IsHQ         bool   `gorm:"default:false" json:"is_hq"`
}
