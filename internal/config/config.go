package config

import (
	"apanel/internal/auth"
	"encoding/json"
	"errors"
	"log"
	"os"
)

const (
	CONFIG_FILE = "config.json"
)

type Config struct {
	Password string `json:"password"`
}

var Cfg Config

func Parse() (err error) {
	bytes, err := os.ReadFile(CONFIG_FILE)
	if errors.Is(err, os.ErrNotExist) {
		err = createDefaultConfig()
		if err != nil {
			return err
		}

		bytes, err = os.ReadFile(CONFIG_FILE)
		if err != nil {
			return err
		}
	}

	err = json.Unmarshal(bytes, &Cfg)
	if err != nil {
		return err
	}

	return nil
}

func createDefaultConfig() error {
	password := auth.GeneratePassword()
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	config := Config{
		Password: hash,
	}
	bytes, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	log.Printf("Password: %s", password)
	return os.WriteFile(CONFIG_FILE, bytes, 0644)
}
