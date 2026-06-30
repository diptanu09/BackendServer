package auth

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func SecureAuthMiddleware() gin.HandlerFunc {
	// Read a secure JWT signing secret key from system environment variables
	secretKey := []byte(os.Getenv("JWT_SECRET_KEY"))
	if len(secretKey) == 0 {
		secretKey = []byte("FALLBACK_DEV_SECRET_CHANGE_THIS_IN_PRODUCTION")
	}

	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Access Denied: Missing cryptographic identity validation token"})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token tracking format pattern"})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Parse and validate the signing signature of the JWT token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return secretKey, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Expired, invalid, or tampered token representation"})
			c.Abort()
			return
		}

		// Token is verified successfully. Continue execution securely.
		c.Next()
	}
}
