package db

import (
	"database/sql"
	"log"
)

type User struct {
	ID      int     `json:"id"`
	Email   string  `json:"email"`
	Balance float64 `json:"balance"`
	Role    string  `json:"role"` // 'user' or 'admin'
}

type Trade struct {
	ID         int     `json:"id"`
	UserID     int     `json:"user_id"`
	Asset      string  `json:"asset"`
	Direction  string  `json:"direction"` // 'CALL' or 'PUT'
	Amount     float64 `json:"amount"`
	OpenPrice  float64 `json:"open_price"`
	ClosePrice float64 `json:"close_price"`
	Status     string  `json:"status"` // 'PENDING', 'WON', 'LOST'
	Payout     float64 `json:"payout"`
	CreatedAt  string  `json:"created_at"`
	ExpiresAt  string  `json:"expires_at"`
}

func InitTables(db *sql.DB) {
	usersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INT AUTO_INCREMENT PRIMARY KEY,
		email VARCHAR(255) NOT NULL UNIQUE,
		password VARCHAR(255) NOT NULL,
		balance DECIMAL(15, 2) DEFAULT 10000.00,
		role VARCHAR(50) DEFAULT 'user',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	tradesTable := `
	CREATE TABLE IF NOT EXISTS trades (
		id INT AUTO_INCREMENT PRIMARY KEY,
		user_id INT NOT NULL,
		asset VARCHAR(50) NOT NULL,
		direction VARCHAR(10) NOT NULL,
		amount DECIMAL(15, 2) NOT NULL,
		open_price DECIMAL(18, 6) NOT NULL,
		close_price DECIMAL(18, 6) DEFAULT 0.0,
		status VARCHAR(20) DEFAULT 'PENDING',
		payout DECIMAL(15, 2) DEFAULT 0.0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		expires_at TIMESTAMP NULL
	);`

	assetsTable := `
	CREATE TABLE IF NOT EXISTS assets (
		id INT AUTO_INCREMENT PRIMARY KEY,
		symbol VARCHAR(50) NOT NULL UNIQUE,
		name VARCHAR(100) NOT NULL,
		active BOOLEAN DEFAULT TRUE
	);`

	settingsTable := `
	CREATE TABLE IF NOT EXISTS settings (
		` + "`key`" + ` VARCHAR(100) PRIMARY KEY,
		value TEXT NOT NULL
	);`

	_, err := db.Exec(usersTable)
	if err != nil {
		log.Fatalf("Failed to create users table: %v", err)
	}

	_, err = db.Exec(tradesTable)
	if err != nil {
		log.Fatalf("Failed to create trades table: %v", err)
	}

	_, err = db.Exec(assetsTable)
	if err != nil {
		log.Fatalf("Failed to create assets table: %v", err)
	}

	_, err = db.Exec(settingsTable)
	if err != nil {
		log.Fatalf("Failed to create settings table: %v", err)
	}

	// Insert default demo user if not exists
	_, _ = db.Exec(`INSERT IGNORE INTO users (id, email, password, balance, role) VALUES (1, 'demo@fasttrader.com', 'password', 10000.00, 'user')`)
	_, _ = db.Exec(`INSERT IGNORE INTO users (id, email, password, balance, role) VALUES (2, 'admin@fasttrader.com', 'password', 50000.00, 'admin')`)

	// Insert default assets
	_, _ = db.Exec(`INSERT IGNORE INTO assets (symbol, name, active) VALUES ('C:EURUSD', 'EUR/USD', TRUE)`)
	_, _ = db.Exec(`INSERT IGNORE INTO assets (symbol, name, active) VALUES ('C:GBPUSD', 'GBP/USD', TRUE)`)
	_, _ = db.Exec(`INSERT IGNORE INTO assets (symbol, name, active) VALUES ('X:BTCUSD', 'Bitcoin / USD', TRUE)`)
}
