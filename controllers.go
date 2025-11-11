package main

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/golang-jwt/jwt/v5"
)

var SecretKey = []byte("secretkey")

func Signup(c *gin.Context) {
	var user User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.String(400, "error while binding json")
		return
	}

	result := DB.Where("name=?", user.Username).First(&User{})

	if result.Error == nil {
		c.String(400, "user laready exists")
		return
	}

	if err := DB.Create(&user).Error; err != nil {
		c.String(400, "error while creating user")
	}

	c.String(201, "signup succesfull")
}

func Login(c *gin.Context) {
	var user User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.String(400, "error binding json")
		return
	}

	userr := DB.Where("username=? AND password=?", user.Username, user.Password).First(&User{})

	if userr.Error != nil {
		c.String(400, "user not found")
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": user.Username,
		"exp":      time.Now().Add(15 * time.Minute).Unix(),
	})

	tokenstring, err := token.SignedString(SecretKey)

	if err != nil {
		c.String(400, "error while creating token")
		return
	}

	c.JSON(200, gin.H{
		"status":      "logged in",
		"accesstoken": tokenstring,
	})

}

func Authmiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenstring := c.GetHeader("Authorization")

		if tokenstring == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, "bad request")
			return
		}

		tokenstring = strings.TrimPrefix(tokenstring, "Bearer ")

		token, err := jwt.Parse(tokenstring, func(t *jwt.Token) (any, error) {
			return SecretKey, nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, "bad request")
			return
		}

		c.Set("token", token)
	}
}

func Logout(c *gin.Context) {
	incoming, _ := c.Get("token")

	token := incoming.(*jwt.Token)

	claims := token.Claims.(jwt.MapClaims)

	username := claims["username"].(string)

	result := DB.Model(&User{}).Where("username=?", username).Update("status", false)

	if result.Error != nil {
		c.String(400, "error while logging out ")
		return
	}

	c.JSON(200, gin.H{
		"status": "user " + username + "loggedout",
	})
}
