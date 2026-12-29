package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	config "github.com/danilovdenis/gomigrator/internal/config"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		_, err := fmt.Fprintf(os.Stderr, "gomigrator: %v\n", err)
		if err != nil {
			return
		}
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("не переданы аргументы")
	}

	cmd, cmdArgs := args[0], args[1:]

	if cmd == "help" {
		fmt.Printf("помощь\n")
		return nil
	}

	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	cfg, err := config.Load(fs, cmdArgs)
	if err != nil {
		return err
	}

	switch cmd {
	case "create":
		name := fs.Arg(0) // позиционный аргумент после флагов
		if name == "" {
			return fmt.Errorf("не передано имя миграции")
		}
		fmt.Printf("создание миграции %q (dir=%s, type=%s)\n", name, cfg.Dir, cfg.Type)
	case "up":
		fmt.Printf("применение миграций (dsn=%s)\n", cfg.DSN)
	case "down":
		fmt.Printf("откат миграции (dsn=%s)\n", cfg.DSN)
	case "redo":
		fmt.Printf("повтор последней миграции (dsn=%s)\n", cfg.DSN)
	case "status":
		fmt.Printf("вывод статуса миграций (dsn=%s)\n", cfg.DSN)
	case "dbversion":
		fmt.Printf("вывод версии БД (dsn=%s)\n", cfg.DSN)
	default:
		return fmt.Errorf("неизвестная команда %q", cmd)
	}

	return nil
}
