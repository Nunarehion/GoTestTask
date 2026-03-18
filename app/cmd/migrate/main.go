// ~/Рабочий стол/Projects/GoTestTask/app/cmd/migrate/main.go
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"database/sql"

	_ "github.com/lib/pq"
	"gopkg.in/yaml.v3"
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
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run cmd/migrate/main.go [up|down]")
	}

	command := os.Args[1]

	configFile, err := os.ReadFile("configs/config.yaml")
	if err != nil {
		log.Fatal("Failed to read config:", err)
	}

	var config Config
	if err := yaml.Unmarshal(configFile, &config); err != nil {
		log.Fatal("Failed to parse config:", err)
	}

	connStr := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		config.Database.Host, config.Database.Port,
		config.Database.User, config.Database.Password,
		config.Database.DBName, config.Database.SSLMode,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	createMigrationsTable(db)

	switch command {
	case "up":
		runMigrationsUp(db)
	case "down":
		runMigrationsDown(db)
	default:
		log.Fatal("Unknown command. Use 'up' or 'down'")
	}
}

func createMigrationsTable(db *sql.DB) {
	_, err := db.Exec(`
        CREATE TABLE IF NOT EXISTS schema_migrations (
            id SERIAL PRIMARY KEY,
            version VARCHAR(50) UNIQUE NOT NULL,
            applied_at TIMESTAMP DEFAULT NOW()
        )
    `)
	if err != nil {
		log.Fatal("Failed to create migrations table:", err)
	}
}

func runMigrationsUp(db *sql.DB) {
	files, err := filepath.Glob("migrations/*.up.sql")
	if err != nil {
		log.Fatal("Failed to read migrations:", err)
	}

	sort.Strings(files)

	for _, file := range files {
		version := strings.TrimSuffix(filepath.Base(file), ".up.sql")

		var exists bool
		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)", version).Scan(&exists)
		if err != nil {
			log.Fatal("Failed to check migration:", err)
		}

		if exists {
			fmt.Printf("⏭️  Migration %s already applied, skipping\n", version)
			continue
		}

		content, err := os.ReadFile(file)
		if err != nil {
			log.Fatal("Failed to read migration file:", err)
		}

		fmt.Printf("▶️  Applying migration %s...\n", version)

		tx, err := db.Begin()
		if err != nil {
			log.Fatal("Failed to begin transaction:", err)
		}

		if _, err := tx.Exec(string(content)); err != nil {
			tx.Rollback()
			log.Fatalf("Failed to execute migration %s: %v", version, err)
		}

		if _, err := tx.Exec("INSERT INTO schema_migrations (version) VALUES ($1)", version); err != nil {
			tx.Rollback()
			log.Fatal("Failed to record migration:", err)
		}

		if err := tx.Commit(); err != nil {
			log.Fatal("Failed to commit transaction:", err)
		}

		fmt.Printf("✅ Migration %s applied successfully\n", version)
	}
}

func runMigrationsDown(db *sql.DB) {
	files, err := filepath.Glob("migrations/*.down.sql")
	if err != nil {
		log.Fatal("Failed to read migrations:", err)
	}

	sort.Sort(sort.Reverse(sort.StringSlice(files)))

	for _, file := range files {
		version := strings.TrimSuffix(filepath.Base(file), ".down.sql")

		content, err := os.ReadFile(file)
		if err != nil {
			log.Fatal("Failed to read migration file:", err)
		}

		fmt.Printf("▶️  Rolling back migration %s...\n", version)

		tx, err := db.Begin()
		if err != nil {
			log.Fatal("Failed to begin transaction:", err)
		}

		if _, err := tx.Exec(string(content)); err != nil {
			tx.Rollback()
			log.Fatalf("Failed to execute down migration %s: %v", version, err)
		}

		if _, err := tx.Exec("DELETE FROM schema_migrations WHERE version = $1", version); err != nil {
			tx.Rollback()
			log.Fatal("Failed to remove migration record:", err)
		}

		if err := tx.Commit(); err != nil {
			log.Fatal("Failed to commit transaction:", err)
		}

		fmt.Printf("✅ Migration %s rolled back successfully\n", version)
		break
	}
}
