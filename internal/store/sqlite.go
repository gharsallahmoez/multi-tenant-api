package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

// NewSQLiteDB opens a SQLite connection and configures it.
func NewSQLiteDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec("PRAGMA foreign_keys=ON"); err != nil {
		return nil, err
	}
	return db, nil
}

// Init runs all *.sql files in sqlDir.
func Init(db *sql.DB, sqlDir string, log *slog.Logger) error {
	files, err := filepath.Glob(filepath.Join(sqlDir, "*.sql"))
	if err != nil {
		return fmt.Errorf("reading sql directory: %w", err)
	}
	if len(files) == 0 {
		return fmt.Errorf("no sql files found in %s", sqlDir)
	}
	sort.Strings(files)
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("reading sql %s: %w", file, err)
		}
		if _, err := db.Exec(string(content)); err != nil {
			return fmt.Errorf("executing migration %s: %w", file, err)
		}
	}
	log.Info("DB initialized successfully")
	return nil
}

// Seed reads seed data from a JSON file and inserts it into the database.
func Seed(db *sql.DB, seedFile string, log *slog.Logger) error {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM tenants").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		log.Info("database already seeded, skipping")
		return nil
	}

	log.Info("seeding database", "file", seedFile)
	content, err := os.ReadFile(seedFile)
	if err != nil {
		return fmt.Errorf("reading seed file: %w", err)
	}

	var data map[string][]map[string]string
	if err := json.Unmarshal(content, &data); err != nil {
		return fmt.Errorf("parsing seed file: %w", err)
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, t := range data["tenants"] {
		if _, err := tx.Exec("INSERT INTO tenants (id) VALUES (?)", t["id"]); err != nil {
			return fmt.Errorf("seeding tenant %s: %w", t["id"], err)
		}
	}

	for _, u := range data["users"] {
		role := domain.Role(u["role"])
		if !role.IsValid() {
			return fmt.Errorf("seed data error: user %s has invalid role %q (valid: admin, viewer)", u["email"], u["role"])
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(u["password"]), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("hashing password for %s: %w", u["email"], err)
		}
		if _, err := tx.Exec(
			"INSERT INTO users (id, email, password, tenant_id, role) VALUES (?, ?, ?, ?, ?)",
			u["id"], u["email"], string(hash), u["tenant_id"], string(role),
		); err != nil {
			return fmt.Errorf("seeding user %s: %w", u["email"], err)
		}
	}

	for _, p := range data["projects"] {
		if _, err := tx.Exec(
			"INSERT INTO projects (id, name, tenant_id, created_at) VALUES (?, ?, ?, ?)",
			p["id"], p["name"], p["tenant_id"], time.Now().UTC(),
		); err != nil {
			return fmt.Errorf("seeding project %s: %w", p["id"], err)
		}
	}

	log.Info("seed complete")
	return tx.Commit()
}
