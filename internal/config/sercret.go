package config

import (
	"log"
	"os"

	"github.com/spf13/viper"
)

type SecretConfig struct {
	JWTSecret   string
	MongoDBPass string
}

var Secret SecretConfig

func LoadSecret(secretPath string) {
	v := viper.New()
	v.SetConfigFile(secretPath)
	v.SetConfigType("env")
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err == nil {
		Secret.JWTSecret = v.GetString("JWT_SECRET")
		Secret.MongoDBPass = v.GetString("MONGODB_PASS")
	} else {
		// fallback จาก env ตรงๆ
		Secret.JWTSecret = os.Getenv("JWT_SECRET")
		Secret.MongoDBPass = os.Getenv("MONGODB_PASS")
	}

	if Secret.JWTSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}
}
