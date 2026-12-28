package config

import (
	"encoding/json"
	"log"
	"os"
)

const configFileName = "/.gatorconfig.json"

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func getConfigFilePath() string {
	homeDir, _ := os.UserHomeDir()
	return homeDir + configFileName
}

func Read() *Config {
	configFilePath := getConfigFilePath()
	contents, _ := os.ReadFile(configFilePath)

	var config Config
	if err := json.Unmarshal(contents, &config); err != nil {
		log.Fatal("error unmarshaling json: ", err)
	}

	return &config
}

func write(cfg Config) error {
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	err = os.WriteFile(getConfigFilePath(), data, 0600)
	if err != nil {
		return err
	}

	return nil
}

func (c Config) SetUser(username string) {
	c.CurrentUserName = username
	err := write(c)
	if err != nil {
		log.Fatal(err)
	}
}
