package main

import (
	"ApiTest/Common"
	"ApiTest/Controller"
	"ApiTest/Entity"
	"ApiTest/env"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"log"
)

func connectToDatabase() (*gorm.DB, error) {
	env.InitEnv(env.Local)
	dsn := env.GetEnv(env.CONNECTION)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	Common.DB = db
	return db, nil
}

func main() {
	db, err := connectToDatabase()
	if err != nil {
		log.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()
	db.AutoMigrate(&Entity.Worker{})
	router := gin.Default()

	router.POST("/", Controller.CreateWorker)
	router.GET("/", Controller.GetAllWorkers)
	router.GET("/:id", Controller.GetWorkerById)
	router.PUT("/:id", Controller.UpdateWorker)

	router.Run()
}
