package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoURL   string
	MongoDB    string
	ServerPort string
}

func Load() (Config, error) {
	// godotenv.Load() will read the .env file and set the environment variables
	//os.getenv() will read the environment variables and return the value

	if err := godotenv.Load(); err != nil {
		return Config{}, fmt.Errorf("Failed to load .env")
	}

	mongoURI, err := extractEnv("MONGO_URI")
	if err != nil {
		return Config{}, err
	}

	mongoDB, err := extractEnv("MONGO_DB_NAME")
	if err != nil {
		return Config{}, err
	}

	port, err := extractEnv("PORT")
	if err != nil {
		return Config{}, err
	}

	return Config{
		MongoURL:   mongoURI,
		MongoDB:    mongoDB,
		ServerPort: port,
	}, nil

}

func extractEnv(key string) (string, error) {
	val := os.Getenv(key)

	if val == "" {
		return "", fmt.Errorf("Environment variable %s not set", key)
	}
	return val, nil
}
