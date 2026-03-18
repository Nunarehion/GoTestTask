package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"gopkg.in/yaml.v3"

	userRepo "app/internal/user/repository/postgres"
	usecase "app/internal/user/service"
	"app/pkg/postgres"
)

type Config struct {
	Database struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		DBName   string `yaml:"dbname"`
		SSLMode  string `yaml:"sslmode"`
	} `yaml:"database"`
}

func main() {
	// 1. Читаем конфиг
	configFile, err := os.ReadFile("configs/config.yaml")
	if err != nil {
		log.Fatal("Failed to read config:", err)
	}

	var config Config
	if err := yaml.Unmarshal(configFile, &config); err != nil {
		log.Fatal("Failed to parse config:", err)
	}

	// 2. Подключаемся к БД (твой pkg/postgres возвращает *sql.DB)
	sqlDB, err := postgres.NewClient(postgres.Config{
		Host:     config.Database.Host,
		Port:     config.Database.Port,
		User:     config.Database.User,
		Password: config.Database.Password,
		DBName:   config.Database.DBName,
		SSLMode:  config.Database.SSLMode,
	})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// 3. Оборачиваем в sqlx (теперь db это *sqlx.DB)
	db := sqlx.NewDb(sqlDB, "postgres")
	defer db.Close()

	log.Println("✅ Connected to database successfully!")

	// 4. Создаем репозиторий (передаем *sqlx.DB)
	userRepo := userRepo.NewUserRepo(db)

	// 5. Создаем сервис (передаем репозиторий)
	userService := usecase.NewUserService(userRepo)

	// 6. Пример использования (раскомментируй когда захочешь проверить)
	user, isNew, err := userService.CreateUser("Test User", "test@mail.com", "password123")
	if err != nil {
		log.Printf("Error: %v", err)
	} else {
		if isNew {
			log.Printf("✅ Новый пользователь создан с ID: %d", user.ID)
		} else {
			log.Printf("⚠️ Пользователь уже существует с ID: %d", user.ID)
		}
		log.Printf("Данные пользователя: %+v", user)
	}

	// 7. Ждем сигнала завершения
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("👋 Shutting down...")
}
