package model

import "gorm.io/gorm"

type Store struct {
	gorm.Model
	CompanyName        string `gorm:"unique;not null" json:"name"`
	BusinessType       string `json:"business_type"`
	BusinessTypeID     uint   `json:"business_type_id"`     // Foreign key to BusinessType
	CustomBusinessType string `json:"custom_business_type"` // For user-defined business types
	BusinessDesc       string `json:"business_desc"`

	LocationCode  string `json:"location_code" binding:"required"`
	AddressDetail string `json:"address_detail" binding:"required"`

	OwnerName  string `json:"owner_name"`
	OwnerEmail string `json:"owner_email"`
	OwnerPhone string `json:"owner_phone"`

	IsPhoneVerified bool `gorm:"default:false" json:"is_phone_verified"`
	IsEmailVerified bool `gorm:"default:false" json:"is_email_verified"`
	IsActive        bool `json:"is_active"`

	AgreedToTerms bool `gorm:"default:false" json:"agreed_to_terms"`
}
