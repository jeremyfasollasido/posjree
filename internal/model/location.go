package model

type MasterLocation struct {
	ID           uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	VillageCode  string `gorm:"UniqueIndex" json:"village_code"`
	VillageName  string `gorm:"index" json:"village_name"`
	DistrictName string `gorm:"index" json:"district_name"`
	CityName     string `gorm:"index" json:"city_name"`
	ProvinceName string `gorm:"index" json:"province_name"`
	FullAddress  string `gorm:"index" json:"full_address"`
}

type VillageJSON struct {
	Code   int    `json:"code"`
	Name   string `json:"name"`
	Parent struct {
		Code   int    `json:"code"`
		Name   string `json:"name"`
		Parent struct {
			Code   int    `json:"code"`
			Name   string `json:"name"`
			Parent struct {
				Code int    `json:"code"`
				Name string `json:"name"`
			} `json:"parent"`
		} `json:"parent"`
	} `json:"parent"`
}
