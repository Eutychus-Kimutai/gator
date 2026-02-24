package internal

import (
	"encoding/json"
	"fmt"
	"os"
)

func ReadConfig() *Config {
	path, err := GetConfigFilePath()
	if err != nil {
		fmt.Printf("error getting path: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("error reading file: %v", err)
	}
	con := &Config{}
	if err := json.Unmarshal(data, &con); err != nil {
		fmt.Printf("err decodeing json: %v", err)
	}
	return con
}
