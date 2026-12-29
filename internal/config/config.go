package config

import (
	"errors"
	"flag"
	"fmt"
)

type Type string

const (
	TypeSQL Type = "sql"
	TypeGo  Type = "go"
)

type Config struct {
	DSN  string
	Dir  string
	Type Type
}

func (c *Config) Validate() error {
	if c.DSN == "" {
		return errors.New("DSN is required")
	}

	if c.Dir == "" {
		return errors.New("dir is required")
	}

	if c.Type != TypeSQL && c.Type != TypeGo {
		return fmt.Errorf("invalid type %q: want go or sql", c.Type)
	}

	return nil
}

func (c *Config) Bind(fs *flag.FlagSet) {
	fs.StringVar(&c.DSN, "dsn", "", "DSN подключения к БД")
	fs.StringVar(&c.Dir, "dir", "", "директория с файлами миграций")
	fs.StringVar((*string)(&c.Type), "type", "sql", "тип миграций: go|sql")
}
