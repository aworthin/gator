package config

import (
	"encoding/json"
	"fmt"
	"os"
)

const configFileName = ".gatorconfig.json"

func (c Config) String() string {
	return fmt.Sprintf("DBURI: %s, CurrentUserName: %s", c.DBURL, c.CurrentUserName)
}

// Add -
func Read() (Config, error) {

	configFile, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}

	//read file from homeDir
	content, err := os.ReadFile(configFile)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{}

	err = json.Unmarshal(content, &cfg)
	if err != nil {
		return Config{}, err
	}

	//parse into Config structure
	return cfg, nil
}

// SetUser -
func (c *Config) SetUser(user string) error {
	c.CurrentUserName = user
	err := write(*c)
	return err
}

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return homeDir + "/" + configFileName, nil
}

func write(cfg Config) error {
	jsonData, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	configFile, err := getConfigFilePath()
	if err != nil {
		return err
	}

	err = os.WriteFile(configFile, jsonData, 0644) // 0644 sets read/write permissions for owner, read-only for others
	if err != nil {
		return err
	}

	return nil
}
