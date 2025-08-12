package middleware

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	models "github.com/VikasMeshram2708/go-auth-app/internals/models/user"
	"github.com/VikasMeshram2708/go-auth-app/internals/utils/db"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func RequireAuth(c *gin.Context) {
	// get the cookie
	tokenString, err := c.Cookie("Authorization")
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
	}

	secret := os.Getenv("JWT_SECRET")

	if secret == "" {
		c.AbortWithStatus(http.StatusUnauthorized)
	}

	// validate / decode it
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		// hmacSampleSecret is a []byte containing your secret, e.g. []byte("my_secret_key")
		return secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		log.Fatal(err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		// check the exp
		if float64(time.Now().Unix()) > claims["exp"].(float64) {
			c.AbortWithStatus(http.StatusUnauthorized)
		}
		// find the user with that token sub
		var user models.User
		db.DB.First(&user, claims["sub"])

		if user.ID == 0 {
			c.AbortWithStatus(http.StatusUnauthorized)
		}
		// attach to req
		c.Set("user", user)
		// continue
		c.Next()
	} else {
		fmt.Println(err)
	}
}
