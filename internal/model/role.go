package model

import "gorm.io/gorm"

type Role struct {
	gorm.Model
	Name        string `gorm:"unique;not null" json:"name"`
	Description string `json:"description"`
	RoleCode    string `gorm:"type:varchar(10);unique;not null" json:"role_code"`
}
