package database

import (
	"database/sql"
	"fmt"
	"log/slog"

	_ "github.com/mattn/go-sqlite3"
)

func InitDB(dbPath string) (*sql.DB, error) {
	dsn := dbPath + "?_busy_timeout=5000&_journal_mode=WAL&_foreign_keys=on"

	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("ошибка открытия соединения: %w", err)
	}

	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ошибка проверки соединения: %w", err)
	}

	if err := createTables(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("ошибка создания таблиц: %w", err)
	}

	slog.Info("База данных и таблицы успешно инициализированы")
	return db, nil
}

func createTables(db *sql.DB) error {
	currenciesSQL := `
	CREATE TABLE IF NOT EXISTS Currencies (
		Id INTEGER PRIMARY KEY AUTOINCREMENT,
		Code VARCHAR(3) NOT NULL UNIQUE,
		FullName VARCHAR(40) NOT NULL UNIQUE,
		Sign VARCHAR(3)
	);
	`

	exchangeRatesSQL := `
	CREATE TABLE IF NOT EXISTS ExchangeRates (
		Id INTEGER PRIMARY KEY AUTOINCREMENT,
		BaseCurrencyId INTEGER NOT NULL,
		TargetCurrencyId INTEGER NOT NULL,
		Rate TEXT NOT NULL,
		FOREIGN KEY (BaseCurrencyId) REFERENCES Currencies(Id) ON DELETE CASCADE,
		FOREIGN KEY (TargetCurrencyId) REFERENCES Currencies(Id) ON DELETE CASCADE,
		UNIQUE (BaseCurrencyId, TargetCurrencyId)
	);
	`

	_, err := db.Exec(currenciesSQL)
	if err != nil {
		return fmt.Errorf("ошибка создания таблицы Currencies: %w", err)
	}

	_, err = db.Exec(exchangeRatesSQL)
	if err != nil {
		return fmt.Errorf("ошибка создания таблицы ExchangeRates: %w", err)
	}

	return nil
}
