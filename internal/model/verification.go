package model

import (
	"time"

	"gorm.io/gorm"
)

type VerificationOTP struct {
	gorm.Model
	UserID     uint      `gorm:"not null" json:"user_id"`    // Foreign key to User
	Identifier string    `gorm:"not null" json:"identifier"` // Email or Phone Number
	CompanyID  uint      `gorm:"not null" json:"company_id"` // Foreign key to Company
	OTPCode    string    `gorm:"not null" json:"otp"`
	Type       string    `gorm:"not null" json:"type"` // "email" or "phone"
	ExpiresAt  time.Time `gorm:"not null" json:"expires_at"`
	IsUsed     bool      `gorm:"default:false" json:"is_used"`
}
