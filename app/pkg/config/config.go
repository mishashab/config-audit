package config

import (
	grpcserver "config-audit/app/pkg/gRPC/server"
	"config-audit/app/pkg/http/server"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env        string                      `yaml:"env" env-default:"local"`
	HttpServer httpserver.HttpServer       `yaml:"http_server"`
	GRPCServer grpcserver.GRPCServerConfig `yaml:"grpc_server"`
}

func LoadConfig() *Config {
	//configPath := os.Getenv("CONFIG_PATH")
	configPath := "config/config.yaml"
	if configPath == "" {
		log.Fatal("CONFIG_PATH is not set in environment")
	}

	if _, err := os.Stat(configPath); os.IsExist(err) {
		log.Fatalf("config file does not exist: %s, %s", configPath, err)
	}

	var cfg Config

	err := cleanenv.ReadConfig(configPath, &cfg)
	if err != nil {
		log.Fatalf("cannot read config: %s", err)
	}
	return &cfg
}
