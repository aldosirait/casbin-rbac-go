package middleware

import (
	"article-rbac/models"
	"net/http"
	"strconv"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AuthMiddleware(db *gorm.DB, enforcer *casbin.Enforcer) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Simulasi autentikasi sederhana menggunakan header X-User-ID
		userIDStr := c.GetHeader("X-User-ID")
		if userIDStr == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
			c.Abort()
			return
		}

		userID, err := strconv.Atoi(userIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			c.Abort()
			return
		}

		var user models.User
		if err := db.First(&user, userID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Set("enforcer", enforcer)
		c.Next()
	}
}

func CheckPermission(obj, act string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		currentUser := user.(models.User)
		enforcer := c.MustGet("enforcer").(*casbin.Enforcer)

		// PENTING: Gunakan username untuk enforce, bukan role!
		// Casbin akan otomatis lookup role dari grouping policy
		allowed, err := enforcer.Enforce(currentUser.Username, obj, act)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Permission check failed"})
			c.Abort()
			return
		}

		if !allowed {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Permission denied",
				"debug": map[string]interface{}{
					"username": currentUser.Username,
					"role":     currentUser.Role,
					"object":   obj,
					"action":   act,
				},
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
