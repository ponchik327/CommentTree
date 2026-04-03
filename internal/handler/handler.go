package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/wb-go/wbf/logger"

	"github.com/ponchik327/CommentTree/internal/domain"
)

// Svc интерфейс сервиса, используемый хендлером.
type Svc interface {
	Create(ctx context.Context, body string, parentID *int) (domain.Comment, error)
	GetAll(ctx context.Context, page int) ([]domain.Comment, int, error)
	GetByID(ctx context.Context, id int) ([]domain.Comment, error)
	Delete(ctx context.Context, id int) error
	Search(ctx context.Context, query string) ([]domain.Comment, error)
}

// Handler содержит HTTP-хендлеры сервиса.
type Handler struct {
	svc Svc
	log logger.Logger
}

// New создаёт Handler.
func New(svc Svc, log logger.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

// Register регистрирует маршруты на ServeMux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.Handle("GET /", http.FileServer(http.Dir("web")))
	mux.HandleFunc("POST /comments/", h.createComment)
	mux.HandleFunc("GET /comments/", h.getAllComments)
	mux.HandleFunc("GET /comments/search", h.searchComments)
	mux.HandleFunc("GET /comments/{id}", h.getCommentByID)
	mux.HandleFunc("DELETE /comments/{id}", h.deleteComment)
}

// Middleware логирующая обёртка для http.Handler.
func (h *Handler) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		ctx := logger.SetRequestID(r.Context(), logger.GenerateRequestID())
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(rw, r.WithContext(ctx))

		h.log.LogRequest(ctx, r.Method, r.URL.Path, rw.statusCode, time.Since(start))
	})
}

// responseWriter перехватывает статус-код для логирования.
type responseWriter struct {
	http.ResponseWriter
	statusCode    int
	headerWritten bool
}

func (rw *responseWriter) WriteHeader(code int) {
	if !rw.headerWritten {
		rw.statusCode = code
		rw.headerWritten = true
	}

	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	if !rw.headerWritten {
		rw.WriteHeader(http.StatusOK)
	}

	return rw.ResponseWriter.Write(b)
}

// --- helpers ---

func (h *Handler) writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(v); err != nil {
		h.log.Error("handler: encode response", "error", err)
	}
}

func (h *Handler) writeError(w http.ResponseWriter, status int, msg string) {
	h.writeJSON(w, status, map[string]string{"error": msg})
}

// --- handlers ---

func (h *Handler) createComment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Body string `json:"body"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.log.Warn("createComment: decode body", "error", err)
		h.writeError(w, http.StatusBadRequest, "invalid request body")

		return
	}

	var parentID *int

	if p := r.URL.Query().Get("parent"); p != "" {
		id, err := strconv.Atoi(p)
		if err != nil || id < 1 {
			h.writeError(w, http.StatusBadRequest, "invalid parent id")

			return
		}

		parentID = &id
	}

	req.Body = strings.TrimSpace(req.Body)
	if req.Body == "" {
		h.writeError(w, http.StatusBadRequest, "invalid body")

		return
	}

	comment, err := h.svc.Create(r.Context(), req.Body, parentID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidParent):
			h.writeError(w, http.StatusNotFound, err.Error())
		default:
			h.log.Error("createComment: internal", "error", err)
			h.writeError(w, http.StatusInternalServerError, "internal server error")
		}

		return
	}

	h.writeJSON(w, http.StatusCreated, comment)
}

func (h *Handler) getAllComments(w http.ResponseWriter, r *http.Request) {
	page := 1

	if p := r.URL.Query().Get("page"); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 {
			h.writeError(w, http.StatusBadRequest, "invalid page")

			return
		}

		page = n
	}

	comments, totalPages, err := h.svc.GetAll(r.Context(), page)
	if err != nil {
		h.log.Error("getAllComments: internal", "error", err)
		h.writeError(w, http.StatusInternalServerError, "internal server error")

		return
	}

	if comments == nil {
		comments = []domain.Comment{}
	}

	h.writeJSON(w, http.StatusOK, map[string]any{
		"comments":    comments,
		"total_pages": totalPages,
	})
}

func (h *Handler) getCommentByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		h.writeError(w, http.StatusBadRequest, "invalid comment id")

		return
	}

	comments, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			h.writeError(w, http.StatusNotFound, "comment not found")

			return
		}

		h.log.Error("getCommentByID: internal", "error", err)
		h.writeError(w, http.StatusInternalServerError, "internal server error")

		return
	}

	if comments == nil {
		comments = []domain.Comment{}
	}

	h.writeJSON(w, http.StatusOK, map[string]any{"comments": comments})
}

func (h *Handler) deleteComment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		h.writeError(w, http.StatusBadRequest, "invalid comment id")

		return
	}

	if err = h.svc.Delete(r.Context(), id); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			h.writeError(w, http.StatusNotFound, "comment not found")

			return
		}

		h.log.Error("deleteComment: internal", "error", err)
		h.writeError(w, http.StatusInternalServerError, "internal server error")

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) searchComments(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	q = strings.TrimSpace(q)
	if q == "" {
		h.writeError(w, http.StatusBadRequest, "query parameter 'q' is required")

		return
	}

	comments, err := h.svc.Search(r.Context(), q)
	if err != nil {
		h.log.Error("searchComments: internal", "error", err)
		h.writeError(w, http.StatusInternalServerError, "internal server error")

		return
	}

	if comments == nil {
		comments = []domain.Comment{}
	}

	h.writeJSON(w, http.StatusOK, map[string]any{"comments": comments})
}
