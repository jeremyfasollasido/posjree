package model

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Username string `gorm:"unique;not null" json:"username"`
	Password string `gorm:"not null" json:"-"`
	FullName string `gorm:"not null" json:"full_name"`
	RoleID   uint   `gorm:"not null" json:"role_id"`
	Role     Role   `gorm:"foreignKey:RoleID" json:"role"`
	UserCode string `gorm:"type:varchar(10);unique;not null" json:"user_code"`

	CompanyID uint  `gorm:"not null" json:"company_id"` // Foreign key to Company
	RegionID  *uint `json:"region_id,omitempty"`        // Nullable for users not tied to a specific region
	AreaID    *uint `json:"area_id,omitempty"`          // Nullable for users not tied to a specific area
	BranchID  *uint `json:"branch_id,omitempty"`        // Nullable for users not tied to a specific branch

	IsPhoneVerified bool `gorm:"default:false" json:"is_phone_verified"`
	IsEmailVerified bool `gorm:"default:false" json:"is_email_verified"`
	IsActive        bool `json:"is_active"`
}
