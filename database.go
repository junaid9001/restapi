package main

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type User struct {
	ID       uint   `gorm:"primaryKey"`
	Username string `json:"username"`
	Password string `json:"password"`
	Status   bool   `json:"status"`
}

var DB *gorm.DB

func Databaseconnection() {
	dsn := "host=localhost user=postgres password=123jndjmd dbname=restapi port=5432 sslmode=disable"
	var err error

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("failed to open connection to db")
		return
	}

	log.Print("connection opened to db")

	DB.AutoMigrate(&User{})
}
