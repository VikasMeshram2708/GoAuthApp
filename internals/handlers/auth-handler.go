package handlers

import (
	"net/http"
	"os"
	"strings"
	"time"

	models "github.com/VikasMeshram2708/go-auth-app/internals/models/user"
	db "github.com/VikasMeshram2708/go-auth-app/internals/utils"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func SignUP(c *gin.Context) {
	var body struct {
		Name      string
		Email     string
		Password  string
		createdAt time.Time
		updateAt  time.Time
	}
	// validate the incomingi data

	if c.ShouldBindJSON(&body) != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Invalid payload",
		})
		return
	}
	// hash the password
	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), 10)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Password hashing failed",
		})
	}
	user := models.User{
		Name:     body.Name,
		Email:    body.Email,
		Password: string(hash),
	}

	result := db.DB.Create(&user)
	// save the user info to DB
	if result.Error != nil {
		// check if duplicate email
		if strings.Contains(result.Error.Error(), "duplicate key value") {
			c.JSON(http.StatusConflict, gin.H{
				"message": "Email already exists",
			})
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to create user",
		})
		return
	}

	// respond
	c.JSON(http.StatusOK, gin.H{
		"message": "User Registered",
	})
	return
}

// Login Handler
func Login(c *gin.Context) {
	// sanitize and parse the incoming data
	var body struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.BindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid request body",
		})
		return
	}

	var user models.User
	// validate the user
	if err := db.DB.First(&user, "email = ?", body.Email).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid email or password",
		})
		return
	}

	// compare the hash
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid credentials",
		})
		return
	}

	// assign jwt
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.ID,
		"nbf": time.Now().Unix(),
		"exp": time.Now().Add(time.Hour * 72).Unix(), // expires in 72 hours
	})

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "JWT secret not configured",
		})
		return
	}

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to sign token",
		})
		return
	}
	c.SetCookie("Authorization", tokenString, 3600*24*30, "", "", false, true)
	c.SetSameSite(http.SameSiteLaxMode)

	// respond
	c.JSON(http.StatusOK, gin.H{
		"message": "Logged In",
		"token":   tokenString,
	})
}

// validate

func Validate(c *gin.Context) {
	user, _ := c.Get("user")
	c.JSON(http.StatusOK, gin.H{
		"message": user,
	})
	return
}
