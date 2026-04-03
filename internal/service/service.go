package service

import (
	"context"

	"github.com/ponchik327/CommentTree/internal/domain"
)

// Repo интерфейс репозитория, используемый сервисом.
type Repo interface {
	Create(ctx context.Context, body string, parentID *int) (domain.Comment, error)
	GetAll(ctx context.Context, page, limit int) ([]domain.Comment, int, error)
	GetByID(ctx context.Context, id int) ([]domain.Comment, error)
	Delete(ctx context.Context, id int) error
	Search(ctx context.Context, query string) ([]domain.Comment, error)
}

// Service реализует бизнес-логику работы с комментариями.
type Service struct {
	repo      Repo
	pageLimit int
}

// New создаёт сервис. pageLimit это количество корневых комментариев на странице.
func New(repo Repo, pageLimit int) *Service {
	return &Service{repo: repo, pageLimit: pageLimit}
}

// Create создаёт комментарий.
func (s *Service) Create(ctx context.Context, body string, parentID *int) (domain.Comment, error) {
	return s.repo.Create(ctx, body, parentID)
}

// GetAll возвращает страницу комментариев и общее число страниц.
func (s *Service) GetAll(ctx context.Context, page int) ([]domain.Comment, int, error) {
	if page < 1 {
		page = 1
	}

	comments, total, err := s.repo.GetAll(ctx, page, s.pageLimit)
	if err != nil {
		return nil, 0, err
	}

	totalPages := (total + s.pageLimit - 1) / s.pageLimit
	if totalPages == 0 {
		totalPages = 1
	}

	return comments, totalPages, nil
}

// GetByID возвращает комментарий и всех его потомков.
func (s *Service) GetByID(ctx context.Context, id int) ([]domain.Comment, error) {
	return s.repo.GetByID(ctx, id)
}

// Delete удаляет комментарий и всех его потомков.
func (s *Service) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

// Search выполняет полнотекстовый поиск.
func (s *Service) Search(ctx context.Context, query string) ([]domain.Comment, error) {
	return s.repo.Search(ctx, query)
}
