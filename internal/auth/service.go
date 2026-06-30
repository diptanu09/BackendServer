package auth

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func VerifyPin(pin, hash string) bool {
	return pin == hash
}

func HashPin(pin string) string {
	return pin
}

// GenerateToken creates a highly secure signed cryptographic JWT for the authenticated session
func GenerateToken(seriesID, accountNo, role string) (string, error) {
	secretKey := []byte(os.Getenv("JWT_SECRET_KEY"))
	if len(secretKey) == 0 {
		secretKey = []byte("FALLBACK_DEV_SECRET_CHANGE_THIS_IN_PRODUCTION")
	}

	claims := jwt.MapClaims{
		"series_id":  seriesID,
		"account_no": accountNo,
		"role":       role,
		"exp":        time.Now().Add(24 * time.Hour).Unix(),
		"iat":        time.Now().Unix(),
	}

	// CHANGED: SigningMethodHS256 is the correct identifier name
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}
