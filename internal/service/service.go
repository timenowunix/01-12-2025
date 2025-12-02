package service

import (
	"bytes"
	"context"
	"fmt"
	"github.com/jung-kurt/gofpdf"
	"wm-01-12/internal/domain"
	"wm-01-12/internal/repository"
)

type Service struct {
	repo   *repository.Repository
	runner RunnerInterface
}

func New(repo *repository.Repository, runner RunnerInterface) *Service {
	return &Service{repo: repo, runner: runner}
}

type RunnerInterface interface {
	Push(taskID int)
}

// CreateTask - Создание задачи с ссылками
func (s *Service) CreateTask(ctx context.Context, urls []string) (int, error) {
	// 1. создаём задачу
	taskID, err := s.repo.CreateTask(ctx)
	if err != nil {
		return 0, err
	}

	// 2. добавляем ссылки
	if err := s.repo.AddLinks(ctx, taskID, urls); err != nil {
		return 0, err
	}

	// отдать задачу раннеру
	s.runner.Push(taskID)

	return taskID, nil
}

// GetLinksByTask - Получить ссылки по задаче
func (s *Service) GetLinksByTask(ctx context.Context, taskID int) ([]domain.Link, error) {
	return s.repo.GetLinksByTask(ctx, taskID)
}

// GetLinksByTasks - Получить ссылки по списку задач (для PDF)
func (s *Service) GetLinksByTasks(ctx context.Context, taskIDs []int) (map[int][]domain.Link, error) {
	result := make(map[int][]domain.Link)

	for _, id := range taskIDs {
		links, err := s.repo.GetLinksByTask(ctx, id)
		if err != nil {
			return nil, err
		}
		result[id] = links
	}

	return result, nil
}

// BuildTaskResponse - Сформировать JSON-ответ по задаче
func (s *Service) BuildTaskResponse(links []domain.Link) map[string]string {
	resp := make(map[string]string)

	for _, l := range links {
		resp[l.URL] = l.Status
	}

	return resp
}

// BuildReport - Сформировать PDF-отчёт
func (s *Service) BuildReport(ctx context.Context, taskIDs []int) ([]byte, error) {
	// грузим ссылки для всех задач
	data := make(map[int][]domain.Link)

	for _, id := range taskIDs {
		links, err := s.repo.GetLinksByTask(ctx, id)
		if err != nil {
			return nil, err
		}
		data[id] = links
	}

	// генерируем PDF
	return generatePDF(data)
}

func generatePDF(data map[int][]domain.Link) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "", 12)

	for taskID, links := range data {
		pdf.Cell(0, 10, fmt.Sprintf("Task %d:", taskID))
		pdf.Ln(10)

		for _, link := range links {
			line := fmt.Sprintf("%s — %s (%d)", link.URL, link.Status, link.HTTPCode)
			pdf.Cell(0, 8, line)
			pdf.Ln(8)
		}

		pdf.Ln(10)
	}

	buf := new(bytes.Buffer)
	err := pdf.Output(buf)
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
