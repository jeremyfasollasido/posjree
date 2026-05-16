package dto

type RegisterCompanyRequest struct {
	CompanyName    string `json:"company_name" binding:"required"`
	BusinessTypeID uint   `json:"business_type_id" binding:"required"`
	BusinessDesc   string `json:"business_desc"`
	LocationCode   string `json:"location_code" binding:"required"`
	AddressDetail  string `json:"address_detail" binding:"required"`

	OwnerName  string `json:"owner_name" binding:"required"`
	OwnerEmail string `json:"owner_email" binding:"required,email"`
	OwnerPhone string `json:"owner_phone" binding:"required"`
	Password   string `json:"password" binding:"required,min=8"`

	AgreeedToTerms bool `json:"agreed_to_terms" binding:"required"`
}

type RegisterUserAndBusinessRequest struct {
	//Owner Info
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Phone    string `json:"phone" binding:"required"`

	//Company Info
	BusinessName   string `json:"business_name" binding:"required"`
	BusinessTypeID uint   `json:"business_type_id" binding:"required"`
	LocationCode   string `json:"location_code" binding:"required"`
	AddressDetail  string `json:"address_detail" binding:"required"`

	AgreeedToTerms bool `json:"agreed_to_terms" binding:"required"`
}
