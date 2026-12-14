package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	DbUrl           string `json:"db_url,omitempty"`
	CurrentUserName string `json:"current_user_name,omitempty"`
}

const confFileName = ".gatorconfig.json"

func Read() (Config, error) {
	configFilePath, err := getConfigPath()
	if err != nil {
		return Config{}, err
	}

	f, err := os.Open(configFilePath)

	if err != nil {
		return Config{}, err
	}
	defer func(f *os.File) {
		_ = f.Close()
	}(f)

	jsonData := Config{}
	err = json.NewDecoder(f).Decode(&jsonData)
	if err != nil {
		return Config{}, err
	}

	return jsonData, nil
}

func (c Config) SetUser(u string) error {
	c.CurrentUserName = u

	return write(&c)
}

func getConfigPath() (string, error) {

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, confFileName), nil
}

func write(c *Config) (err error) {

	configFilePath, err := getConfigPath()
	if err != nil {
		return err
	}

	f, err := os.Create(configFilePath)
	if err != nil {
		return err
	}

	defer func() {
		closeErr := f.Close()
		if closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	return json.NewEncoder(f).Encode(c)
}
