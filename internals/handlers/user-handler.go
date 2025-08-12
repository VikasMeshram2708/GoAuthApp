package handlers

import (
	"net/http"
	"strings"
	"time"

	models "github.com/VikasMeshram2708/go-auth-app/internals/models/user"
	db "github.com/VikasMeshram2708/go-auth-app/internals/utils"
	"github.com/gin-gonic/gin"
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
