package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ponchik327/CommentTree/internal/domain"
	"github.com/ponchik327/CommentTree/internal/service"
)

var testComment = domain.Comment{ID: 1, Body: "hello", Depth: 0, CreatedAt: time.Now()}

// --- Create ---

func TestService_Create_Root(t *testing.T) {
	repo := new(mockRepo)
	svc := service.New(repo, 10)

	repo.On("Create", context.Background(), "hello", (*int)(nil)).Return(testComment, nil)

	got, err := svc.Create(context.Background(), "hello", nil)
	require.NoError(t, err)
	assert.Equal(t, testComment, got)
	repo.AssertExpectations(t)
}

func TestService_Create_Child(t *testing.T) {
	repo := new(mockRepo)
	svc := service.New(repo, 10)

	parentID := 5
	child := domain.Comment{ID: 2, Body: "reply", Depth: 1, CreatedAt: time.Now()}
	repo.On("Create", context.Background(), "reply", &parentID).Return(child, nil)

	got, err := svc.Create(context.Background(), "reply", &parentID)
	require.NoError(t, err)
	assert.Equal(t, child, got)
	repo.AssertExpectations(t)
}

func TestService_Create_InvalidParent(t *testing.T) {
	repo := new(mockRepo)
	svc := service.New(repo, 10)

	parentID := 999
	repo.On("Create", context.Background(), "text", &parentID).Return(domain.Comment{}, domain.ErrInvalidParent)

	_, err := svc.Create(context.Background(), "text", &parentID)
	assert.ErrorIs(t, err, domain.ErrInvalidParent)
	repo.AssertExpectations(t)
}

// --- GetAll ---

func TestService_GetAll(t *testing.T) {
	const pageLimit = 10

	tests := []struct {
		name           string
		pageIn         int
		total          int
		wantPageCalled int
		wantTotalPages int
	}{
		{name: "normal page", pageIn: 2, total: 25, wantPageCalled: 2, wantTotalPages: 3},
		{name: "page<1 normalised to 1", pageIn: 0, total: 5, wantPageCalled: 1, wantTotalPages: 1},
		{name: "no comments -> totalPages=1", pageIn: 1, total: 0, wantPageCalled: 1, wantTotalPages: 1},
		{name: "exactly divisible", pageIn: 1, total: 20, wantPageCalled: 1, wantTotalPages: 2},
		{name: "negative page normalised", pageIn: -3, total: 10, wantPageCalled: 1, wantTotalPages: 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := new(mockRepo)
			svc := service.New(repo, pageLimit)

			comments := []domain.Comment{testComment}
			repo.On("GetAll", context.Background(), tc.wantPageCalled, pageLimit).
				Return(comments, tc.total, nil)

			gotComments, gotPages, err := svc.GetAll(context.Background(), tc.pageIn)
			require.NoError(t, err)
			assert.Equal(t, comments, gotComments)
			assert.Equal(t, tc.wantTotalPages, gotPages)
			repo.AssertExpectations(t)
		})
	}
}

func TestService_GetAll_RepoError(t *testing.T) {
	repo := new(mockRepo)
	svc := service.New(repo, 10)

	repoErr := errors.New("db down")
	repo.On("GetAll", context.Background(), 1, 10).Return([]domain.Comment(nil), 0, repoErr)

	_, _, err := svc.GetAll(context.Background(), 1)
	assert.ErrorIs(t, err, repoErr)
	repo.AssertExpectations(t)
}

// --- GetByID ---

func TestService_GetByID_Success(t *testing.T) {
	repo := new(mockRepo)
	svc := service.New(repo, 10)

	comments := []domain.Comment{testComment}
	repo.On("GetByID", context.Background(), 1).Return(comments, nil)

	got, err := svc.GetByID(context.Background(), 1)
	require.NoError(t, err)
	assert.Equal(t, comments, got)
	repo.AssertExpectations(t)
}

func TestService_GetByID_NotFound(t *testing.T) {
	repo := new(mockRepo)
	svc := service.New(repo, 10)

	repo.On("GetByID", context.Background(), 999).Return([]domain.Comment(nil), domain.ErrNotFound)

	_, err := svc.GetByID(context.Background(), 999)
	assert.ErrorIs(t, err, domain.ErrNotFound)
	repo.AssertExpectations(t)
}

// --- Delete ---

func TestService_Delete_Success(t *testing.T) {
	repo := new(mockRepo)
	svc := service.New(repo, 10)

	repo.On("Delete", context.Background(), 1).Return(nil)

	err := svc.Delete(context.Background(), 1)
	require.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestService_Delete_NotFound(t *testing.T) {
	repo := new(mockRepo)
	svc := service.New(repo, 10)

	repo.On("Delete", context.Background(), 999).Return(domain.ErrNotFound)

	err := svc.Delete(context.Background(), 999)
	assert.ErrorIs(t, err, domain.ErrNotFound)
	repo.AssertExpectations(t)
}

// --- Search ---

func TestService_Search_Success(t *testing.T) {
	repo := new(mockRepo)
	svc := service.New(repo, 10)

	comments := []domain.Comment{testComment}
	repo.On("Search", context.Background(), "привет").Return(comments, nil)

	got, err := svc.Search(context.Background(), "привет")
	require.NoError(t, err)
	assert.Equal(t, comments, got)
	repo.AssertExpectations(t)
}

func TestService_Search_RepoError(t *testing.T) {
	repo := new(mockRepo)
	svc := service.New(repo, 10)

	repoErr := errors.New("db error")
	repo.On("Search", context.Background(), "q").Return([]domain.Comment(nil), repoErr)

	_, err := svc.Search(context.Background(), "q")
	assert.ErrorIs(t, err, repoErr)
	repo.AssertExpectations(t)
}
