package handler

import (
	"net/http"
	"posjree/internal/dto"
	"posjree/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService    *service.AuthService
	companyService *service.CompanyService
}

func NewAuthHandler(authService *service.AuthService, companyService *service.CompanyService) *AuthHandler {
	return &AuthHandler{authService: authService, companyService: companyService}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterCompanyRequest

	//1. Validate the incoming JSON request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	//2. Call the service layer to handle company registration
	err := h.companyService.RegisterNewBusiness(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Company registered successfully"})

}

func (h *AuthHandler) VerifyOTP(c *gin.Context) {
	var req struct {
		Identifier string `json:"identifier" binding:"required"` // Bisa username atau email
		Code       string `json:"code" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.authService.VerifyOTP(req.Identifier, req.Code)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "OTP verified successfully"})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := h.authService.Login(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Login successful",
		"token":   token,
	})
}
