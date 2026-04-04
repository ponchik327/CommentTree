package service_test

import (
	"context"

	"github.com/ponchik327/CommentTree/internal/domain"
	"github.com/stretchr/testify/mock"
)

type mockRepo struct {
	mock.Mock
}

func (m *mockRepo) Create(ctx context.Context, body string, parentID *int) (domain.Comment, error) {
	args := m.Called(ctx, body, parentID)
	return args.Get(0).(domain.Comment), args.Error(1)
}

func (m *mockRepo) GetAll(ctx context.Context, page, limit int) ([]domain.Comment, int, error) {
	args := m.Called(ctx, page, limit)
	return args.Get(0).([]domain.Comment), args.Int(1), args.Error(2)
}

func (m *mockRepo) GetByID(ctx context.Context, id int) ([]domain.Comment, error) {
	args := m.Called(ctx, id)
	return args.Get(0).([]domain.Comment), args.Error(1)
}

func (m *mockRepo) Delete(ctx context.Context, id int) error {
	return m.Called(ctx, id).Error(0)
}

func (m *mockRepo) Search(ctx context.Context, query string) ([]domain.Comment, error) {
	args := m.Called(ctx, query)
	return args.Get(0).([]domain.Comment), args.Error(1)
}
