package storage

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type migration struct {
	Version int
	Path    string
}

func Migrate(db *sql.DB) error {
	// 1. Создаём таблицу версий
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY
		);
	`)
	if err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	// 2. Читаем список выполненных миграций
	executed := map[int]bool{}
	rows, err := db.Query(`SELECT version FROM schema_migrations`)
	if err != nil {
		return fmt.Errorf("read schema_migrations: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err == nil {
			executed[v] = true
		}
	}

	// 3. Ищем *.up.sql
	files, err := filepath.Glob("internal/storage/migrations/*.up.sql")
	if err != nil {
		return fmt.Errorf("glob migrations: %w", err)
	}

	var list []migration
	for _, f := range files {
		base := filepath.Base(f) // "0001_init.up.sql"

		// номер миграции — первые 4 цифры
		parts := strings.Split(base, "_")
		if len(parts) < 1 {
			continue
		}

		vStr := strings.TrimSuffix(parts[0], "") // "0001"
		v, err := strconv.Atoi(vStr)
		if err != nil {
			return fmt.Errorf("bad migration filename %s: %w", base, err)
		}

		list = append(list, migration{
			Version: v,
			Path:    f,
		})
	}

	// 4. Сортировка по версии
	sort.Slice(list, func(i, j int) bool {
		return list[i].Version < list[j].Version
	})

	// 5. Применение миграций
	for _, m := range list {
		if executed[m.Version] {
			continue // уже выполнена
		}

		sqlBytes, err := ioutil.ReadFile(m.Path)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", m.Path, err)
		}

		if _, err := db.Exec(string(sqlBytes)); err != nil {
			return fmt.Errorf("exec migration %s: %w", m.Path, err)
		}

		_, err = db.Exec(`INSERT INTO schema_migrations(version) VALUES (?)`, m.Version)
		if err != nil {
			return fmt.Errorf("record migration %d: %w", m.Version, err)
		}

		fmt.Printf("Applied migration %04d\n", m.Version)
	}

	return nil
}
