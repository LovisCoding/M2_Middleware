package helpers

// CreateTables
// Creates the tables if they do not exist yet. Called at startup.
func CreateTables() error {
	// tags and categories are JSON arrays stored as text: they are only read whole, and filtered in Go
	// deliveries: "did I already send this article to this subscription?" -> composite primary key
	schemes := []string{
		`CREATE TABLE IF NOT EXISTS subscriptions (
			id               VARCHAR(36) PRIMARY KEY NOT NULL,
			label            TEXT NOT NULL,
			channel          VARCHAR(32) NOT NULL,
			target           TEXT NOT NULL,
			tags             TEXT NOT NULL DEFAULT '[]',
			categories       TEXT NOT NULL DEFAULT '[]',
			include_degraded BOOLEAN NOT NULL DEFAULT 0,
			enabled          BOOLEAN NOT NULL DEFAULT 1,
			created_at       DATETIME NOT NULL,
			last_sent_at     DATETIME,
			last_error       TEXT
		);`,
		`CREATE TABLE IF NOT EXISTS deliveries (
			subscription_id VARCHAR(36) NOT NULL,
			article_id      VARCHAR(36) NOT NULL,
			sent_at         DATETIME NOT NULL,
			PRIMARY KEY (subscription_id, article_id),
			FOREIGN KEY (subscription_id) REFERENCES subscriptions(id) ON DELETE CASCADE
		);`,
	}

	for _, scheme := range schemes {
		if _, err := DB.Exec(scheme); err != nil {
			return err
		}
	}
	return nil
}
