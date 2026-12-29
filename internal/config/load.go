package config

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// DefaultFileName — имя файла конфигурации по умолчанию.
const DefaultFileName = "gomigrator.yaml"

// fileConfig — схема файла конфигурации.
type fileConfig struct {
	DSN  string `yaml:"dsn"`
	Dir  string `yaml:"dir"`
	Type string `yaml:"type"`
}

// Load
// Приоритет источников: флаги > переменные окружения > файл.
func Load(fs *flag.FlagSet, args []string) (*Config, error) {
	cfg := &Config{}
	configPath := fs.String("config", "", "путь к файлу конфигурации (по умолчанию ./gomigrator.yaml)")
	cfg.Bind(fs)

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	changed := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) { changed[f.Name] = true })

	path := *configPath
	explicit := path != ""
	if !explicit {
		path = os.Getenv("GOMIGRATOR_CONFIG")
		if path == "" {
			path = DefaultFileName
		}
	}
	fc, err := loadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist) && !explicit:
	case err != nil:
		return nil, err
	}
	if !changed["dsn"] {
		setIfNotEmpty(&cfg.DSN, fc.DSN)
	}
	if !changed["dir"] {
		setIfNotEmpty(&cfg.Dir, fc.Dir)
	}
	if !changed["type"] {
		setIfNotEmpty((*string)(&cfg.Type), fc.Type)
	}

	if !changed["dsn"] {
		setIfNotEmpty(&cfg.DSN, os.Getenv("GOMIGRATOR_DSN"))
	}
	if !changed["dir"] {
		setIfNotEmpty(&cfg.Dir, os.Getenv("GOMIGRATOR_DIR"))
	}
	if !changed["type"] {
		setIfNotEmpty((*string)(&cfg.Type), os.Getenv("GOMIGRATOR_TYPE"))
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// loadFile читает YAML-файл.
func loadFile(path string) (fileConfig, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return fileConfig{}, fmt.Errorf("read config %s: %w", path, err)
	}
	var fc fileConfig
	if err := yaml.Unmarshal([]byte(os.ExpandEnv(string(b))), &fc); err != nil {
		return fileConfig{}, fmt.Errorf("parse config %s: %w", path, err)
	}
	return fc, nil
}

func setIfNotEmpty(dst *string, v string) {
	if v != "" {
		*dst = v
	}
}
