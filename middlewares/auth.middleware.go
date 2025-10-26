package middlewares

import (
	"net/http"
	"strings"

	"go_basic/config"
	userDto "go_basic/dto"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header missing"})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Authorization header"})
			c.Abort()
			return
		}

		tokenString := parts[1]

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrInvalidType
			}
			return config.JwtSecret, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		claimsMap := token.Claims.(jwt.MapClaims)["user"].(map[string]interface{})
		userClaims := userDto.UserClaims{
			ID:    uint(claimsMap["id"].(float64)), // jwt map returns float64 for numbers
			Name:  claimsMap["name"].(string),
			Email: claimsMap["email"].(string),
		}

		c.Set("user", userClaims)
		c.Next()
	}
}
