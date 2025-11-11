package main

import "github.com/gin-gonic/gin"

func main() {
	r := gin.Default()

	Databaseconnection()

	r.POST("/signup", Signup)
	r.POST("/login", Login)

	r.GET("/logout", Authmiddleware(), Logout)

	r.Run(":8080")
}
