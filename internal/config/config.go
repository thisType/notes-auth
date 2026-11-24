package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoUri  string
	MongoDb   string
	Port      string
	JwtSecret string
}

func Load() (Config, error) {
	// load env
	if err := godotenv.Load(); err != nil {
		return Config{}, fmt.Errorf("missing env")
	}

	mongoUri, err := getProcessVariable("MONGO_URI")
	if err != nil {
		return Config{}, fmt.Errorf("Env invalid envkey")
	}

	mongoDb, err := getProcessVariable("MONGO_DB_NAME")
	if err != nil {
		return Config{}, fmt.Errorf("Env invalid envkey")
	}

	port, err := getProcessVariable("PORT")
	if err != nil {
		return Config{}, fmt.Errorf("Env invalid envkey")
	}

	jwtSecret, err := getProcessVariable("JWT_SECRET")
	if err != nil {
		return Config{}, fmt.Errorf("Missing Jwt Secret")
	}

	return Config{MongoUri: mongoUri, MongoDb: mongoDb, Port: port, JwtSecret: jwtSecret}, nil

}

func getProcessVariable(key string) (string, error) {
	val := os.Getenv(key)
	if val == "" {
		return "", fmt.Errorf("Env key not found")
	}
	return val, nil

}
