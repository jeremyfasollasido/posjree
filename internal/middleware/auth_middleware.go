package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func AuthorizeRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("userRole")

		isAllowed := false
		for _, role := range allowedRoles {
			if role == userRole {
				isAllowed = true
				break
			}
		}

		if !exists || !isAllowed {
			c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden: You don't have permission to access this resource"})
			c.Abort()
			return
		}
		c.Next()
	}
}
