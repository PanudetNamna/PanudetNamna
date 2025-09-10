package config

import (
	"log"

	"github.com/spf13/viper"
)

type AppConfig struct {
	App struct {
		Port int
		Env  string
	}
	GRPC struct {
		Port int
		Env  string
	}
	MongoDB struct {
		URI      string
		Database string
	}
}

var Cfg AppConfig

func LoadConfig(configPath string) {
	v := viper.New()
	v.SetConfigFile(configPath)
	v.SetConfigType("yaml")
	if err := v.ReadInConfig(); err != nil {
		log.Fatalf("Config file error: %v", err)
	}
	if err := v.Unmarshal(&Cfg); err != nil {
		log.Fatalf("Config unmarshal error: %v", err)
	}
}
