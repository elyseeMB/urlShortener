package config

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

type AppConfig struct {
	DatabaseTable  string
	DriverName     string
	DataSourceName string
}

func NewConfig() *AppConfig {
	return &AppConfig{
		DatabaseTable:  "UrlShortenerTable",
		DriverName:     "sqlite",
		DataSourceName: "./shortener_database.db",
	}
}

func (config *AppConfig) InitDatabase() *sql.DB {
	db, err := sql.Open(config.DriverName, config.DataSourceName)
	if err != nil {
		panic(err)
	}

	query := `CREATE TABLE IF NOT EXISTS UrlShortenerTable (
		id TEXT PRIMARY KEY,
		orignal_url TEXT NOT NULL,
		short_code TEXT NOT NULL,
		created_at DATETIME NOT NULL
	)`

	_, err = db.Exec(query)
	if err != nil {
		panic(err)
	}
	return db
}
