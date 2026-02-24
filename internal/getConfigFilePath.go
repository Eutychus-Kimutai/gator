package internal

import (
	"fmt"
	"os"
	"path/filepath"
)

func GetConfigFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("error getting home dir")
		return "", err
	}

	path := filepath.Join(home, configFileName)
	return path, nil
}
