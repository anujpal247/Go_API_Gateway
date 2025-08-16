package env

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func Load() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file")
	}
}

func GetString(key string, fallback string) string {
	value, ok := os.LookupEnv(key)

	if !ok {
		return fallback
	}

	return value
}

func GetInt(key string, fallback int) int {
	stringVal, ok := os.LookupEnv(key)

	if !ok {
		return fallback
	}

	intVal, err := strconv.Atoi(stringVal)
	if err != nil {
		fmt.Println("Error converting string to int", err)
		return fallback
	}

	return intVal
}

func GetBool(key string, fallback bool) bool {
	stringVal, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}

	boolVal, err := strconv.ParseBool(stringVal)

	if err != nil {
		fmt.Println("Error converting string to bool", err)
		return fallback
	}

	return boolVal
}
