package envcfg

import (
	"log"

	"github.com/joho/godotenv"
)

func LoadEnvCfg() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
}
