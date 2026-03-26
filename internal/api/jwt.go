package api

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/harmony/internal/data"
)

const tokenTTL = 15 * time.Minute

var Secret = []byte("TEST")

// generateAccessToken creates a new JWT access token
func GenerateAccessToken(user *data.User) (string, error) {
	// Set the expiration time
	expirationTime := time.Now().Add(tokenTTL)

	// Create the JWT claims
	claims := jwt.MapClaims{
		"sub":      user.Id,               // subject (user ID)
		"username": user.Username,         // custom claim
		"exp":      expirationTime.Unix(), // expiration time
		"iat":      time.Now().Unix(),     // issued at time
	}

	// Create the token with claims
	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)

	// Sign the token with our secret key
	tokenString, err := token.SignedString(Secret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func getAccessTokenExpiry(token string) time.Time {
	expiration := time.Now().Add(15 * time.Minute)
	parser := new(jwt.Parser)
	claims := jwt.MapClaims{}

	if _, _, err := parser.ParseUnverified(token, claims); err != nil {
		return expiration
	}

	exp, ok := claims["exp"].(float64)
	if !ok || exp <= 0 {
		return expiration
	}
	return time.Unix(int64(exp), 0)
}

func getKeyId(token string) (string, error) {
	unverified, _, err := jwt.NewParser().ParseUnverified(token, jwt.MapClaims{})
	if err != nil {
		return "", errors.New("malformed token")
	}

	kid, ok := unverified.Header["kid"].(string)
	if !ok || kid == "" {
		return "", errors.New("missing kid in token header")
	}
	return kid, nil
}

func SetJWTCookie(c fiber.Ctx, token string) {
	c.Cookie(&fiber.Cookie{
		Name:     "jwt",
		Value:    token,
		Expires:  getAccessTokenExpiry(token),
		HTTPOnly: true,
		Secure:   c.Protocol() == "https",
		SameSite: "Lax",
	})
}

func CreateAuthMiddleware(roomStorage *data.RoomsStorage) func(c fiber.Ctx) error {
	return func(c fiber.Ctx) error {
		tokenString := c.Cookies("jwt")

		if tokenString == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "missing token cookie",
			})
		}

		kid, err := getKeyId(tokenString)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error":   err.Error(),
			})
		}

		claims, err := roomStorage.VerifyWithKey(data.SignedPayload{
			KeyId: kid,
			Token: tokenString,
		})

		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error":   err.Error(),
			})
		}

		c.Locals("userID", claims["sub"])
		c.Locals("username", claims["username"])

		return c.Next()
	}

}
