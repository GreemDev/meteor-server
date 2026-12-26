package core

import (
	"encoding/json"
	"os"

	"github.com/caarlos0/env"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog/log"
)

type Config struct {
	Port              int    `json:"port"`
	Debug             bool   `json:"debug"`
	BaritoneMcVersion string `json:"baritone_mc_version"`
}

type PrivateConfig struct {
	Token string `env:"BACKEND_TOKEN"`
}

var config Config
var privateConfig PrivateConfig

func LoadConfig() {
	// Config
	f, err := os.ReadFile("config.json")
	if err != nil {
		log.Fatal().Err(err).Send()
	}

	err = json.Unmarshal(f, &config)
	if err != nil {
		log.Fatal().Err(err).Send()
	}

	// Private config

	err = godotenv.Load()
	if err != nil {
		log.Fatal().Err(err).Send()
	}

	privateConfig = PrivateConfig{}
	err = env.Parse(&privateConfig)
	if err != nil {
		log.Fatal().Err(err).Send()
	}
}

func GetConfig() Config {
	return config
}

func GetPrivateConfig() PrivateConfig {
	return privateConfig
}
