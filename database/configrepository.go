package database

import (
	"context"
	"database/sql"
)

type ConfigRepository struct{ db *sql.DB }

func InitializeConfigSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS config(
		default_location TEXT
	);
	`
	_, err := db.Exec(schema)
	return err
}

type Config struct {
	DefaultLocation string
}

func NewConfigRepository(db *sql.DB) *ConfigRepository {
	return &ConfigRepository{db: db}
}

func (r *ConfigRepository) GetConfig(ctx context.Context) (*Config, error) {
	config := &Config{}
	query := `SELECT default_location FROM config ORDER BY rowid LIMIT 1;`
	err := r.db.QueryRowContext(ctx, query).Scan(&config.DefaultLocation)
	if err == sql.ErrNoRows {
		return config, nil
	}
	if err != nil {
		return nil, err
	}
	return config, nil
}

func (r *ConfigRepository) GetUserConfigPath(ctx context.Context) (string, error) {
	config, err := r.GetConfig(ctx)
	if err != nil {
		return "", err
	}
	return config.DefaultLocation, nil
}

func (r *ConfigRepository) SetDefaultLocation(ctx context.Context, location string) error {
	result, err := r.db.ExecContext(ctx, `UPDATE config SET default_location = ?;`, location)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows > 0 {
		return nil
	}
	_, err = r.db.ExecContext(ctx, `INSERT INTO config (default_location) VALUES (?);`, location)
	return err
}
