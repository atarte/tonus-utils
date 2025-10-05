package utils

import (
	"log"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	App App
	Ssh Ssh
}

type App struct {
	Name    string `env:"APP_NAME,required"`
	Version string `env:"APP_VERSION,required"`
}

type Ssh struct {
	User           string `env:"SSH_USER,required"`
	Address        string `env:"SSH_ADDRESS,required"`
	Port           string `env:"SSH_PORT,required"`
	PublicKeyPath  string `env:"SSH_PUBLIC_KEY_PATH,required"`
	PrivateKeyPath string `env:"SSH_PRIVATE_KEY_PATH,required"`
}

func LoadConfig() *Config {
	err := godotenv.Load()
	// err := godotenv.Load(filepath.Join(".env"))
	if err != nil {
		log.Fatalf("unable to load .env file: %e", err)
	}
	config := Config{}

	if err = env.Parse(&config); err != nil {
		log.Fatalf("unable to parse ennvironment variables: %e", err)
	}

	return &config
}
