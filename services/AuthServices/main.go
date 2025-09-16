package authservices

import (
	"errors"
	"os"
	"time"

	"fiber-pg/lib"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Result struct {
	Error any
	Token string
}

// Token Gernerator by user_id
func GenerateToken(ID string) Result {
	claims := jwt.MapClaims{
		"id":  ID,
		"exp": time.Now().AddDate(0, 0, 7).Unix(),
	}

	// Create token
	generateToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Generate encoded token and send it as response.
	token, err := generateToken.SignedString([]byte(lib.GetEnvJwtSecret()))
	if err != nil {
		return Result{
			Error: err,
			Token: "",
		}
	}

	return Result{
		Token: token,
		Error: nil,
	}
}

// cookie Generator By User token
func GenerateCookieUserToken(token string) *fiber.Cookie {
	return &fiber.Cookie{
		Name:     "user_token",
		Value:    token,
		Path:     "/",
		HTTPOnly: true,
		Secure:   os.Getenv("NODE_ENV") == "production",
		SameSite: "Lax",
		Expires:  time.Now().AddDate(0, 0, 5),
	}
}

type Claims struct {
	ID string `json:"id"`
	jwt.RegisteredClaims
}

func ParseToken(tokenString string) (string, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return "", errors.New("Unexpected Signing Method")
		}
		return []byte(lib.GetEnvJwtSecret()), nil
	})
	if err != nil {
		return "", err
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		if claims.ExpiresAt != nil && claims.ExpiresAt.Before(time.Now()) {
			return "", errors.New("token expired!")
		}
		return claims.ID, nil
	}
	return "", errors.New("invalid token")
}

func HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

func SyncPassword(hashedPassword, passwordFromInput string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(passwordFromInput))
}
