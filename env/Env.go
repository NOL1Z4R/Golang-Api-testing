package env

import (
	"github.com/joho/godotenv"
	"log"
	"os"
	"path/filepath"
)

const (
	CONNECTION = "DATABASE_CONNECTION"
)

const (
	Local = 0
)

func InitEnv(t int) {
	var err error
	if t == Local {
		err = godotenv.Load(filepath.Join("./env", ".env"))
	}
	if err != nil {
		log.Fatal("Error loading .env file")
	}
}

func GetEnv(key string) string {
	return os.Getenv(key)
}
