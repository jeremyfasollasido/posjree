package model

import "gorm.io/gorm"

type BusinessType struct {
	gorm.Model
	TypeName    string `gorm:"varchar(100);unique;not null"`
	Code        string `gorm:"varchar(50);unique;not null"`
	Sector      string `gorm:"varchar(50);not null"` // Retail, Service, Manufacturing, Others
	Description string `gorm:"text"`
}
