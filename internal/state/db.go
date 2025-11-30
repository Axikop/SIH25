package state

import (
	"database/sql"
	"log"
	"time"

	_ "modernc.org/sqlite" // Pure Go SQLite driver
)

var DB *sql.DB

// InitDB creates the local database file and the rollback table
func InitDB() {
	var err error
	// This creates a file named 'hardening.db' in your project folder
	DB, err = sql.Open("sqlite", "hardening.db")
	if err != nil {
		log.Fatal(err)
	}

	// Create the Audit/Rollback Table
	// rule_id: Which rule was changed (e.g., WIN-A-1)
	// prev_value: The setting BEFORE we touched it (The Safety Net)
	// new_value: What we changed it to
	// timestamp: When it happened
	query := `
	CREATE TABLE IF NOT EXISTS rollback_log (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		rule_id TEXT,
		rule_name TEXT,
		prev_value TEXT,
		new_value TEXT,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = DB.Exec(query)
	if err != nil {
		log.Fatalf("Failed to create DB table: %v", err)
	}
}

// LogAction saves the "State Before Fix" (The Snapshot)
func LogAction(ruleID, ruleName, prevVal, newVal string) error {
	query := `INSERT INTO rollback_log (rule_id, rule_name, prev_value, new_value, timestamp) VALUES (?, ?, ?, ?, ?)`
	_, err := DB.Exec(query, ruleID, ruleName, prevVal, newVal, time.Now())
	return err
}

// GetRollbackData retrieves the original value for a specific rule
func GetRollbackData(ruleID string) (string, error) {
	var prevVal string
	// Get the most recent change for this rule
	query := `SELECT prev_value FROM rollback_log WHERE rule_id = ? ORDER BY timestamp DESC LIMIT 1`
	err := DB.QueryRow(query, ruleID).Scan(&prevVal)
	if err != nil {
		return "", err
	}
	return prevVal, nil
}