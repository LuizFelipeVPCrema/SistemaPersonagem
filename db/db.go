package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type Config struct {
	Path        string
	AutoMigrate bool
}

func Open(config Config) (*sql.DB, error) {
	if config.Path == "" {
		config.Path = "data/rpg.db"
	}

	dir := filepath.Dir(config.Path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("erro ao criar diretório do banco: %w", err)
	}

	dsn := fmt.Sprintf(
		"file:%s?cache=shared&mode=rwc",
		config.Path,
	)

	database, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir SQLite: %w", err)
	}

	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(1)

	if err := database.Ping(); err != nil {
		database.Close()
		return nil, fmt.Errorf("erro ao conectar no SQLite: %w", err)
	}

	if err := configureSQLite(database); err != nil {
		database.Close()
		return nil, err
	}

	if config.AutoMigrate {
		if err := RunMigrations(database); err != nil {
			database.Close()
			return nil, err
		}
	}

	return database, nil
}

func configureSQLite(database *sql.DB) error {
	pragmas := []string{
		"PRAGMA foreign_keys = ON;",
		"PRAGMA journal_mode = WAL;",
		"PRAGMA busy_timeout = 5000;",
	}

	for _, pragma := range pragmas {
		if _, err := database.Exec(pragma); err != nil {
			return fmt.Errorf("erro ao configurar SQLite: %w", err)
		}
	}

	return nil
}
