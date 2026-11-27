package config

import (
	"apanel/internal/auth"
	"encoding/json"
	"errors"
	"log"
	"os"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

const (
	CONFIG_FILE = "config.json"
)

type Config struct {
	Password string `json:"password"`
	// Install new releases automatically, see the updater package
	AutoUpdate bool `json:"autoUpdate"`
}

var Cfg Config
var mutex sync.Mutex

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

	if err != nil {
		return err
	}
	var parsed Config
	if err := json.Unmarshal(bytes, &parsed); err != nil {
		return err
	}

	if _, err := bcrypt.Cost([]byte(parsed.Password)); err != nil {
		return errors.New("config contains an invalid password hash")
	}
	Cfg = parsed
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

func AutoUpdate() bool {
	mutex.Lock()
	defer mutex.Unlock()
	return Cfg.AutoUpdate
}

func SetAutoUpdate(enabled bool) error {
	mutex.Lock()
	defer mutex.Unlock()
	updated := Cfg
	updated.AutoUpdate = enabled
	if err := save(updated); err != nil {
		return err
	}
	Cfg = updated
	return nil
}

// save writes the config, only readable by its owner as it holds the password hash.
// It writes a temporary file first, so that a failed write doesn't leave a broken config.
func save(cfg Config) error {
	if cfg.Password == "" {
		return errors.New("cannot save configuration without a password hash")
	}
	bytes, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := CONFIG_FILE + ".tmp"
	if err := os.WriteFile(tmp, bytes, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, CONFIG_FILE)
}
