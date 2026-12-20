package config

import (
	"apanel/internal/auth"
	"encoding/json"
	"errors"
	"log"
	"net"
	"os"
	"strconv"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

const (
	CONFIG_FILE    = "config.json"
	DefaultAddress = "127.0.0.1:3000"
)

type Config struct {
	Address  string `json:"address"`
	Password string `json:"password"`
	// Install new releases automatically, see the updater package
	AutoUpdate bool `json:"autoUpdate"`
}

var cfgState = Config{Address: DefaultAddress}
var mutex sync.Mutex

func readConfig() (Config, error) {
	cfg := Config{Address: DefaultAddress}
	data, err := os.ReadFile(CONFIG_FILE)
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	_, port, err := net.SplitHostPort(cfg.Address)
	if err != nil {
		return cfg, errors.New("config address must be in host:port format")
	}
	number, err := strconv.ParseUint(port, 10, 16)
	if err != nil || number == 0 {
		return cfg, errors.New("config port must be between 1 and 65535")
	}
	return cfg, nil
}

func Parse() error {
	parsed, err := readConfig()
	if errors.Is(err, os.ErrNotExist) {
		password := auth.GeneratePassword()
		if err := savePassword(parsed, password); err != nil {
			return err
		}
		log.Printf("Password: %s", password)
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := bcrypt.Cost([]byte(parsed.Password)); err != nil {
		return errors.New("config contains an invalid password hash")
	}
	cfgState = parsed
	auth.SetPassword(parsed.Password)
	return nil
}

// ResetPassword is for the offline CLI, including first setup and recovery.
func ResetPassword(password string) error {
	cfg, err := readConfig()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return savePassword(cfg, password)
}

func PasswordEnabled() bool {
	mutex.Lock()
	defer mutex.Unlock()
	return cfgState.Password != ""
}

func SetPassword(password string) error {
	mutex.Lock()
	defer mutex.Unlock()
	if cfgState.Password == "" {
		return errors.New("password changes are unavailable in temporary sessions")
	}
	if err := checkCurrentConfig(); err != nil {
		return err
	}
	return savePassword(cfgState, password)
}

// Publish the new hash only after the configuration is safely on disk.
func savePassword(cfg Config, password string) error {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	cfg.Password = hash
	if err := save(cfg); err != nil {
		return err
	}
	cfgState = cfg
	auth.SetPassword(hash)
	return nil
}

func Address() string {
	mutex.Lock()
	defer mutex.Unlock()
	return cfgState.Address
}

func AutoUpdate() bool {
	mutex.Lock()
	defer mutex.Unlock()
	return cfgState.AutoUpdate
}

func SetAutoUpdate(enabled bool) error {
	mutex.Lock()
	defer mutex.Unlock()
	if err := checkCurrentConfig(); err != nil {
		return err
	}
	updated := cfgState
	updated.AutoUpdate = enabled
	if err := save(updated); err != nil {
		return err
	}
	cfgState = updated
	return nil
}

// Don't overwrite an offline password reset while the panel awaits restart.
func checkCurrentConfig() error {
	disk, err := readConfig()
	if err != nil {
		return err
	}
	if disk != cfgState {
		return errors.New("configuration changed on disk; restart the panel")
	}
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
