package main

import (
	"encoding/json"
	"io/ioutil"
	"os"
	"path/filepath"
)

type Config struct {
	Port               int      `json:"port"`
	DbFile             string   `json:"db_file"`
	ObsidianVaultPath  string   `json:"obsidian_vault_path"`
	StudyQuotaMs       int64    `json:"study_quota_ms"`
	Distractions       []string `json:"distractions"`
	LockdownCommand    string   `json:"lockdown_command"`
	UnlockCommand      string   `json:"unlock_command"`
}

var DefaultConfig = Config{
	Port:              9998,
	DbFile:            "xana_records.db",
	ObsidianVaultPath: "/home/overader/Documents/Obsidian Vault/",
	StudyQuotaMs:      3600000, // 1 hora (3,600,000 ms)
	Distractions: []string{
		"youtube.com",
		"reddit.com",
		"twitter.com",
		"facebook.com",
		"instagram.com",
		"tiktok.com",
		"netflix.com",
		"twitch.tv",
		"discord.com",
	},
	LockdownCommand: "",
	UnlockCommand:   "",
}

func LoadConfig() (*Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	configDir := filepath.Join(home, ".config", "xana")
	configPath := filepath.Join(configDir, "config.json")

	// Asegurarse de que el directorio exista
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return nil, err
	}

	// Si el archivo no existe, crear el de configuración por defecto
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		data, err := json.MarshalIndent(DefaultConfig, "", "  ")
		if err != nil {
			return nil, err
		}
		if err := ioutil.WriteFile(configPath, data, 0644); err != nil {
			return nil, err
		}
		return &DefaultConfig, nil
	}

	// Leer el archivo de configuración existente
	data, err := ioutil.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	// Si algún campo quedó vacío, usar el valor por defecto
	if config.Port == 0 {
		config.Port = DefaultConfig.Port
	}
	if config.DbFile == "" {
		config.DbFile = DefaultConfig.DbFile
	}
	if config.ObsidianVaultPath == "" {
		config.ObsidianVaultPath = DefaultConfig.ObsidianVaultPath
	}
	if config.StudyQuotaMs == 0 {
		config.StudyQuotaMs = DefaultConfig.StudyQuotaMs
	}
	if len(config.Distractions) == 0 {
		config.Distractions = DefaultConfig.Distractions
	}

	return &config, nil
}
