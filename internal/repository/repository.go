package repository

import (
	"context"
	"database/sql"
	"wm-01-12/internal/domain"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

// CreateTask - Создаёт новую запись в таблице tasks со статусом "waiting"
func (r *Repository) CreateTask(ctx context.Context) (int, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO tasks(status) VALUES('pending')`)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return int(id), nil
}

// AddLinks - Вставляет ссылки, привязанные к задаче, в таблицу links
func (r *Repository) AddLinks(ctx context.Context, taskID int, urls []string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO links(task_id, url) VALUES (?, ?)`)
	if err != nil {
		tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, url := range urls {
		if _, err := stmt.Exec(taskID, url); err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

// LoadPendingTasks - Возвращает задачи, у которых статус: waiting, in_progress
func (r *Repository) LoadPendingTasks(ctx context.Context) ([]domain.Task, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, status FROM tasks WHERE status IN ('waiting', 'in_progress')`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []domain.Task
	for rows.Next() {
		var t domain.Task
		if err := rows.Scan(&t.ID, &t.Status); err != nil {
			return nil, err
		}
		res = append(res, t)
	}
	return res, nil
}

// MarkInProgressAsWaiting - Меняет статус задач на waiting (при рестарте)
func (r *Repository) MarkInProgressAsWaiting(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET status='waiting' WHERE status='in_progress'`)
	return err
}

// UpdateLinkStatus - Обновляет статус ссылки
func (r *Repository) UpdateLinkStatus(ctx context.Context, linkID int, status string, code int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE links
         SET status = ?, http_code = ?, checked_at = CURRENT_TIMESTAMP
         WHERE id = ?`,
		status, code, linkID)
	return err
}

// SetTaskInProgress - Меняет статус задачи на in_progress
func (r *Repository) SetTaskInProgress(ctx context.Context, taskID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET status='in_progress' WHERE id = ?`, taskID)
	return err
}

// SetTaskDone - Меняет статус задачи на done
func (r *Repository) SetTaskDone(ctx context.Context, taskID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET status='done' WHERE id = ?`, taskID)
	return err
}

// GetLinksByTask - Возвращает ссылки, привязанные к задаче
func (r *Repository) GetLinksByTask(ctx context.Context, taskID int) ([]domain.Link, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, url, status, http_code FROM links WHERE task_id = ?`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []domain.Link
	for rows.Next() {
		var l domain.Link
		if err := rows.Scan(&l.ID, &l.URL, &l.Status, &l.HTTPCode); err != nil {
			return nil, err
		}
		l.TaskID = taskID
		res = append(res, l)
	}
	return res, nil
}
