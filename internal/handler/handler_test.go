package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ponchik327/CommentTree/internal/domain"
	"github.com/ponchik327/CommentTree/internal/handler"
)

var sampleComment = domain.Comment{ID: 1, Body: "hello", Depth: 0, CreatedAt: time.Now()}

func newTestHandler(t *testing.T) (*handler.Handler, *mockSvc) {
	t.Helper()
	svc := new(mockSvc)
	h := handler.New(svc, &noopLogger{})
	return h, svc
}

func newMux(h *handler.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	h.Register(mux)
	return mux
}

func jsonBody(v any) *bytes.Buffer {
	b, _ := json.Marshal(v)
	return bytes.NewBuffer(b)
}

func decodeJSON(t *testing.T, body *bytes.Buffer) map[string]any {
	t.Helper()
	var m map[string]any
	require.NoError(t, json.NewDecoder(body).Decode(&m))
	return m
}

// ============================================================
// POST /comments/
// ============================================================

func TestCreateComment_Success_Root(t *testing.T) {
	h, svc := newTestHandler(t)
	svc.On("Create", anyCtx(), "hello", (*int)(nil)).Return(sampleComment, nil)

	req := httptest.NewRequest(http.MethodPost, "/comments/", jsonBody(map[string]string{"body": "hello"}))
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)
	body := decodeJSON(t, rr.Body)
	assert.EqualValues(t, sampleComment.ID, body["id"])
	svc.AssertExpectations(t)
}

func TestCreateComment_Success_Child(t *testing.T) {
	h, svc := newTestHandler(t)
	parentID := 1
	svc.On("Create", anyCtx(), "reply", &parentID).Return(
		domain.Comment{ID: 2, Body: "reply", Depth: 1, CreatedAt: time.Now()}, nil,
	)

	req := httptest.NewRequest(http.MethodPost, "/comments/?parent=1", jsonBody(map[string]string{"body": "reply"}))
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)
	svc.AssertExpectations(t)
}

func TestCreateComment_EmptyBody(t *testing.T) {
	h, _ := newTestHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/comments/", jsonBody(map[string]string{"body": "   "}))
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
	body := decodeJSON(t, rr.Body)
	assert.Equal(t, "invalid body", body["error"])
}

func TestCreateComment_InvalidJSON(t *testing.T) {
	h, _ := newTestHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/comments/", bytes.NewBufferString("not-json"))
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
	body := decodeJSON(t, rr.Body)
	assert.Equal(t, "invalid request body", body["error"])
}

func TestCreateComment_InvalidParent(t *testing.T) {
	h, _ := newTestHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/comments/?parent=abc", jsonBody(map[string]string{"body": "x"}))
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
	body := decodeJSON(t, rr.Body)
	assert.Equal(t, "invalid parent id", body["error"])
}

func TestCreateComment_NegativeParent(t *testing.T) {
	h, _ := newTestHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/comments/?parent=-1", jsonBody(map[string]string{"body": "x"}))
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestCreateComment_ParentNotFound(t *testing.T) {
	h, svc := newTestHandler(t)
	parentID := 999
	svc.On("Create", anyCtx(), "x", &parentID).Return(domain.Comment{}, domain.ErrInvalidParent)

	req := httptest.NewRequest(http.MethodPost, "/comments/?parent=999", jsonBody(map[string]string{"body": "x"}))
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)
	svc.AssertExpectations(t)
}

func TestCreateComment_InternalError(t *testing.T) {
	h, svc := newTestHandler(t)
	svc.On("Create", anyCtx(), "x", (*int)(nil)).Return(domain.Comment{}, errors.New("db error"))

	req := httptest.NewRequest(http.MethodPost, "/comments/", jsonBody(map[string]string{"body": "x"}))
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	body := decodeJSON(t, rr.Body)
	assert.Equal(t, "internal server error", body["error"])
	svc.AssertExpectations(t)
}

// ============================================================
// GET /comments/
// ============================================================

func TestGetAllComments_Success(t *testing.T) {
	h, svc := newTestHandler(t)
	svc.On("GetAll", anyCtx(), 1).Return([]domain.Comment{sampleComment}, 3, nil)

	req := httptest.NewRequest(http.MethodGet, "/comments/?page=1", nil)
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	body := decodeJSON(t, rr.Body)
	assert.EqualValues(t, 3, body["total_pages"])
	svc.AssertExpectations(t)
}

func TestGetAllComments_EmptyResult(t *testing.T) {
	h, svc := newTestHandler(t)
	svc.On("GetAll", anyCtx(), 1).Return([]domain.Comment(nil), 1, nil)

	req := httptest.NewRequest(http.MethodGet, "/comments/", nil)
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	body := decodeJSON(t, rr.Body)

	comments, ok := body["comments"].([]any)
	assert.True(t, ok, "comments must be an array")
	assert.Empty(t, comments)
	svc.AssertExpectations(t)
}

func TestGetAllComments_InvalidPage(t *testing.T) {
	h, _ := newTestHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/comments/?page=abc", nil)
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestGetAllComments_ZeroPage(t *testing.T) {
	h, _ := newTestHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/comments/?page=0", nil)
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestGetAllComments_InternalError(t *testing.T) {
	h, svc := newTestHandler(t)
	svc.On("GetAll", anyCtx(), 1).Return([]domain.Comment(nil), 0, errors.New("db error"))

	req := httptest.NewRequest(http.MethodGet, "/comments/", nil)
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	svc.AssertExpectations(t)
}

// ============================================================
// GET /comments/search
// ============================================================

func TestSearchComments_Success(t *testing.T) {
	h, svc := newTestHandler(t)
	svc.On("Search", anyCtx(), "текст").Return([]domain.Comment{sampleComment}, nil)

	req := httptest.NewRequest(http.MethodGet, "/comments/search?q=текст", nil)
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	body := decodeJSON(t, rr.Body)
	comments, ok := body["comments"].([]any)
	assert.True(t, ok)
	assert.Len(t, comments, 1)
	svc.AssertExpectations(t)
}

func TestSearchComments_EmptyQuery(t *testing.T) {
	h, _ := newTestHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/comments/search?q=", nil)
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestSearchComments_MissingQuery(t *testing.T) {
	h, _ := newTestHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/comments/search", nil)
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestSearchComments_InternalError(t *testing.T) {
	h, svc := newTestHandler(t)
	svc.On("Search", anyCtx(), "q").Return([]domain.Comment(nil), errors.New("db error"))

	req := httptest.NewRequest(http.MethodGet, "/comments/search?q=q", nil)
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	svc.AssertExpectations(t)
}

// ============================================================
// GET /comments/{id}
// ============================================================

func TestGetCommentByID_Success(t *testing.T) {
	h, svc := newTestHandler(t)
	svc.On("GetByID", anyCtx(), 1).Return([]domain.Comment{sampleComment}, nil)

	req := httptest.NewRequest(http.MethodGet, "/comments/1", nil)
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	body := decodeJSON(t, rr.Body)
	comments, ok := body["comments"].([]any)
	assert.True(t, ok)
	assert.Len(t, comments, 1)
	svc.AssertExpectations(t)
}

func TestGetCommentByID_NotFound(t *testing.T) {
	h, svc := newTestHandler(t)
	svc.On("GetByID", anyCtx(), 999).Return([]domain.Comment(nil), domain.ErrNotFound)

	req := httptest.NewRequest(http.MethodGet, "/comments/999", nil)
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)
	svc.AssertExpectations(t)
}

func TestGetCommentByID_InvalidID(t *testing.T) {
	h, _ := newTestHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/comments/abc", nil)
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestGetCommentByID_ZeroID(t *testing.T) {
	h, _ := newTestHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/comments/0", nil)
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestGetCommentByID_InternalError(t *testing.T) {
	h, svc := newTestHandler(t)
	svc.On("GetByID", anyCtx(), 1).Return([]domain.Comment(nil), errors.New("db error"))

	req := httptest.NewRequest(http.MethodGet, "/comments/1", nil)
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	svc.AssertExpectations(t)
}

// ============================================================
// DELETE /comments/{id}
// ============================================================

func TestDeleteComment_Success(t *testing.T) {
	h, svc := newTestHandler(t)
	svc.On("Delete", anyCtx(), 1).Return(nil)

	req := httptest.NewRequest(http.MethodDelete, "/comments/1", nil)
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNoContent, rr.Code)
	assert.Empty(t, rr.Body.String())
	svc.AssertExpectations(t)
}

func TestDeleteComment_NotFound(t *testing.T) {
	h, svc := newTestHandler(t)
	svc.On("Delete", anyCtx(), 999).Return(domain.ErrNotFound)

	req := httptest.NewRequest(http.MethodDelete, "/comments/999", nil)
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)
	svc.AssertExpectations(t)
}

func TestDeleteComment_InvalidID(t *testing.T) {
	h, _ := newTestHandler(t)

	req := httptest.NewRequest(http.MethodDelete, "/comments/abc", nil)
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestDeleteComment_InternalError(t *testing.T) {
	h, svc := newTestHandler(t)
	svc.On("Delete", anyCtx(), 1).Return(errors.New("db error"))

	req := httptest.NewRequest(http.MethodDelete, "/comments/1", nil)
	rr := httptest.NewRecorder()
	newMux(h).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	svc.AssertExpectations(t)
}

func anyCtx() any {
	return mock.MatchedBy(func(any) bool { return true })
}
