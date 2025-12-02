package tasks

import (
	"context"
	"crypto/tls"
	"net/http"
	"strings"
	"time"
	"wm-01-12/internal/domain"
	"wm-01-12/internal/repository"

	"go.uber.org/zap"
)

type Runner struct {
	repo    *repository.Repository
	log     *zap.SugaredLogger
	workers int

	tasksChan chan domain.Task
}

func NewRunner(repo *repository.Repository, log *zap.SugaredLogger, workers int) *Runner {
	return &Runner{
		repo:      repo,
		log:       log,
		workers:   workers,
		tasksChan: make(chan domain.Task, 100),
	}
}

func (r *Runner) Run(ctx context.Context, pending []domain.Task) {
	// 1. Запускаем воркеры
	for i := 0; i < r.workers; i++ {
		go r.worker(ctx, i)
	}

	// 2. Восстановление задач
	for _, t := range pending {
		r.log.Infof("Restoring task %d", t.ID)
		r.tasksChan <- t
	}

	// 3. Закрывание канала при завершении ctx
	go func() {
		<-ctx.Done()
		r.log.Warn("Runner shutting down, closing tasksChan...")
		close(r.tasksChan)
	}()
}

// Push - отправляем новую задачу
func (r *Runner) Push(taskID int) {
	r.tasksChan <- domain.Task{ID: taskID}
}

func (r *Runner) worker(ctx context.Context, id int) {
	r.log.Infof("Worker %d started", id)

	for {
		select {
		case <-ctx.Done():
			r.log.Infof("Worker %d stopped (ctx cancelled)", id)
			return

		case task, ok := <-r.tasksChan:
			if !ok {
				r.log.Infof("Worker %d stopped (tasksChan closed)", id)
				return
			}

			r.processTask(ctx, id, task)
		}
	}
}

func (r *Runner) processTask(ctx context.Context, id int, task domain.Task) {
	r.log.Infof("Worker %d processing task %d", id, task.ID)

	// 1. ставим in_progress
	_ = r.repo.SetTaskInProgress(ctx, task.ID)

	// 2. получаем ссылки
	links, err := r.repo.GetLinksByTask(ctx, task.ID)
	if err != nil {
		r.log.Errorw("failed to get links", "task", task.ID, "error", err)
		return
	}

	// 3. проверяем ссылки
	for _, link := range links {
		status, code := checkLink(link.URL)
		if err := r.repo.UpdateLinkStatus(ctx, link.ID, status, code); err != nil {
			r.log.Errorw("failed to update link", "link", link.ID, "error", err)
		}
	}

	// 4. done
	_ = r.repo.SetTaskDone(ctx, task.ID)
	r.log.Infof("Worker %d finished task %d", id, task.ID)
}

// checkLink - теперь с таймаутом
func checkLink(url string) (string, int) {
	url = strings.TrimSpace(url)

	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}

	client := http.Client{
		Timeout:   10 * time.Second,
		Transport: tr,
	}

	resp, err := client.Get(url)
	if err != nil {
		return "not available", 0
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return "available", resp.StatusCode
	}
	return "not available", resp.StatusCode
}
