package main

import (
	"log"
	"os"
	v1 "practice7/internal/controller/http/v1"
	"practice7/internal/entity"
	"practice7/internal/usecase/repo"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		// Дефолтный fallback на случай, если .env не прочитался
		dbURL = "host=localhost user=postgres password=das123opa dbname=practice7 port=5432 sslmode=disable"
	}

	// Подключаемся и включаем логирование SQL запросов в терминал
	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Автоматическое создание таблицы
	db.AutoMigrate(&entity.User{})

	r := gin.Default()
	userRepo := &repo.UserRepo{Db: db}
	v1.RegisterRoutes(r, userRepo)

	log.Println("Сервер запущен на http://localhost:8090")
	r.Run(":8090")
}
