package config

import (
	"os"
	"fmt"
	"encoding/json"
	"log"
)

type Config struct {
	DbUrl string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func (cfg *Config) SetUser(user string) {
	cfg.CurrentUserName = user
	
	jsonConfigData, err := json.Marshal(cfg)
	if err != nil {
		log.Fatalf("Error marshalling json: %v", err)
	}
	
	homePath, err := os.UserHomeDir()

	if err != nil {
		log.Fatal(err)
	}

	filePath := fmt.Sprintf("%s/%s", homePath, configFileName)
	file, err := os.Create(filePath)
	defer file.Close()

	_, err = file.Write(jsonConfigData)
	if err != nil {
		log.Fatalf("Error writing to a file: %v", err)
	}
}

const configFileName = ".gatorconfig.json"

func Read() Config {
	homePath, err := os.UserHomeDir()

	if err != nil {
		log.Fatal(err)
	}

	filePath := fmt.Sprintf("%s/%s", homePath, configFileName)

	fileData, err := os.ReadFile(filePath)
	
	if err != nil {
		log.Fatalf("Failed to open path: %v", err)
	}

	var config Config

	if err := json.Unmarshal(fileData, &config); err != nil {
		log.Fatal("Failed to unmarshal JSON: %v", err)
	}

	return config
}
