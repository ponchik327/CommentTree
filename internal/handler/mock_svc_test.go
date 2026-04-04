package handler_test

import (
	"context"
	"time"

	"github.com/ponchik327/CommentTree/internal/domain"
	"github.com/stretchr/testify/mock"
	"github.com/wb-go/wbf/logger"
)

type noopLogger struct{}

func (n *noopLogger) Debug(msg string, args ...any)                                          {}
func (n *noopLogger) Info(msg string, args ...any)                                           {}
func (n *noopLogger) Warn(msg string, args ...any)                                           {}
func (n *noopLogger) Error(msg string, args ...any)                                          {}
func (n *noopLogger) Debugw(msg string, keysAndValues ...any)                                {}
func (n *noopLogger) Infow(msg string, keysAndValues ...any)                                 {}
func (n *noopLogger) Warnw(msg string, keysAndValues ...any)                                 {}
func (n *noopLogger) Errorw(msg string, keysAndValues ...any)                                {}
func (n *noopLogger) Ctx(ctx context.Context) logger.Logger                                  { return n }
func (n *noopLogger) With(args ...any) logger.Logger                                         { return n }
func (n *noopLogger) WithGroup(name string) logger.Logger                                    { return n }
func (n *noopLogger) LogRequest(_ context.Context, _, _ string, _ int, _ time.Duration)      {}
func (n *noopLogger) Log(_ logger.Level, _ string, _ ...logger.Attr)                         {}
func (n *noopLogger) LogAttrs(_ context.Context, _ logger.Level, _ string, _ ...logger.Attr) {}

// --- mock ---

type mockSvc struct {
	mock.Mock
}

func (m *mockSvc) Create(ctx context.Context, body string, parentID *int) (domain.Comment, error) {
	args := m.Called(ctx, body, parentID)
	return args.Get(0).(domain.Comment), args.Error(1)
}

func (m *mockSvc) GetAll(ctx context.Context, page int) ([]domain.Comment, int, error) {
	args := m.Called(ctx, page)
	return args.Get(0).([]domain.Comment), args.Int(1), args.Error(2)
}

func (m *mockSvc) GetByID(ctx context.Context, id int) ([]domain.Comment, error) {
	args := m.Called(ctx, id)
	return args.Get(0).([]domain.Comment), args.Error(1)
}

func (m *mockSvc) Delete(ctx context.Context, id int) error {
	return m.Called(ctx, id).Error(0)
}

func (m *mockSvc) Search(ctx context.Context, query string) ([]domain.Comment, error) {
	args := m.Called(ctx, query)
	return args.Get(0).([]domain.Comment), args.Error(1)
}
