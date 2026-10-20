package cli

import (
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/campaignjson"
	"fmt"
	"os"
)

func loadConfig(path string) (campaign.Config, error) {
	// Путь явно передаётся пользователем через CLI
	//nolint:gosec
	configFile, err := os.Open(path)
	if err != nil {
		return campaign.Config{}, fmt.Errorf("open config: %w", err)
	}

	config, decodeErr := campaignjson.Decode(configFile)
	closeErr := configFile.Close()

	if decodeErr != nil {
		return campaign.Config{}, fmt.Errorf("decode config: %w", decodeErr)
	}
	if closeErr != nil {
		return campaign.Config{}, fmt.Errorf("close config: %w", closeErr)
	}

	return config, nil
}
