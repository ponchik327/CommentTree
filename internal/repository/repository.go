package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"

	"github.com/ponchik327/CommentTree/internal/domain"
)

// Repository выполняет SQL-запросы к PostgreSQL.
type Repository struct {
	db        *pgxdriver.Postgres
	pathWidth int
}

// New создаёт репозиторий. pathWidth это ширина выравнивания
// строки для одного элемента пути в path.
// пример для pathWidth=5
// "комментарий id=5" path:"00005/"
// -"ответ id=10"     path:"00005/00010/".
func New(db *pgxdriver.Postgres, pathWidth int) *Repository {
	return &Repository{db: db, pathWidth: pathWidth}
}

// Create создаёт комментарий. Если parentID == nil, значит корневой.
func (r *Repository) Create(ctx context.Context, body string, parentID *int) (domain.Comment, error) {
	if parentID == nil {
		return r.createRoot(ctx, body)
	}

	return r.createChild(ctx, body, *parentID)
}

func (r *Repository) createRoot(ctx context.Context, body string) (domain.Comment, error) {
	const q = `
		WITH new_id AS (
			SELECT nextval('comments_id_seq') AS id
		)
		INSERT INTO comments (id, path, body, depth)
		SELECT id, lpad(id::text, $2, '0'), $1, 0 FROM new_id
		RETURNING id, body, depth, created_at`

	var c domain.Comment

	err := r.db.Pool.QueryRow(ctx, q, body, r.pathWidth).Scan(
		&c.ID, &c.Body, &c.Depth, &c.CreatedAt,
	)
	if err != nil {
		return domain.Comment{}, fmt.Errorf("repository.createRoot: %w", err)
	}

	return c, nil
}

func (r *Repository) createChild(ctx context.Context, body string, parentID int) (domain.Comment, error) {
	var parentPath string
	var parentDepth int

	err := r.db.Pool.QueryRow(ctx,
		`SELECT path, depth FROM comments WHERE id = $1`, parentID,
	).Scan(&parentPath, &parentDepth)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Comment{}, domain.ErrInvalidParent
		}

		return domain.Comment{}, fmt.Errorf("repository.createChild get parent: %w", err)
	}

	const q = `
		WITH new_id AS (
			SELECT nextval('comments_id_seq') AS id
		)
		INSERT INTO comments (id, path, body, depth)
		SELECT id, $3 || '/' || lpad(id::text, $4, '0'), $1, $2 FROM new_id
		RETURNING id, body, depth, created_at`

	var c domain.Comment

	err = r.db.Pool.QueryRow(ctx, q, body, parentDepth+1, parentPath, r.pathWidth).Scan(
		&c.ID, &c.Body, &c.Depth, &c.CreatedAt,
	)
	if err != nil {
		return domain.Comment{}, fmt.Errorf("repository.createChild: %w", err)
	}

	return c, nil
}

// GetAll возвращает срез комментариев для указанной страницы и общее число корневых комментариев.
func (r *Repository) GetAll(ctx context.Context, page, limit int) ([]domain.Comment, int, error) {
	offset := (page - 1) * limit

	const q = `
		WITH roots AS (
			SELECT path
			FROM comments
			WHERE depth = 0
			ORDER BY created_at ASC
			LIMIT $1 OFFSET $2
		)
		SELECT c.id, c.body, c.depth, c.created_at
		FROM comments c
		JOIN roots r ON c.path = r.path OR c.path LIKE r.path || '/%'
		ORDER BY c.path`

	rows, err := r.db.Pool.Query(ctx, q, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("repository.GetAll query: %w", err)
	}

	defer rows.Close()

	var comments []domain.Comment

	for rows.Next() {
		var c domain.Comment
		if scanErr := rows.Scan(&c.ID, &c.Body, &c.Depth, &c.CreatedAt); scanErr != nil {
			return nil, 0, fmt.Errorf("repository.GetAll scan: %w", scanErr)
		}

		comments = append(comments, c)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("repository.GetAll rows: %w", err)
	}

	var total int

	if err = r.db.Pool.QueryRow(ctx, `SELECT count(*) FROM comments WHERE depth = 0`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("repository.GetAll count: %w", err)
	}

	return comments, total, nil
}

// GetByID возвращает комментарий с указанным id и всех его потомков.
func (r *Repository) GetByID(ctx context.Context, id int) ([]domain.Comment, error) {
	var path string

	err := r.db.Pool.QueryRow(ctx, `SELECT path FROM comments WHERE id = $1`, id).Scan(&path)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}

		return nil, fmt.Errorf("repository.GetByID get path: %w", err)
	}

	rows, err := r.db.Pool.Query(ctx,
		`SELECT id, body, depth, created_at FROM comments WHERE path = $1 OR path LIKE $1 || '/%' ORDER BY path`,
		path,
	)
	if err != nil {
		return nil, fmt.Errorf("repository.GetByID query: %w", err)
	}

	defer rows.Close()

	var comments []domain.Comment

	for rows.Next() {
		var c domain.Comment
		if scanErr := rows.Scan(&c.ID, &c.Body, &c.Depth, &c.CreatedAt); scanErr != nil {
			return nil, fmt.Errorf("repository.GetByID scan: %w", scanErr)
		}

		comments = append(comments, c)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("repository.GetByID rows: %w", err)
	}

	return comments, nil
}

// Delete удаляет комментарий и всех его потомков.
func (r *Repository) Delete(ctx context.Context, id int) error {
	var path string

	err := r.db.Pool.QueryRow(ctx, `SELECT path FROM comments WHERE id = $1`, id).Scan(&path)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}

		return fmt.Errorf("repository.Delete get path: %w", err)
	}

	if _, err = r.db.Pool.Exec(ctx, `DELETE FROM comments WHERE path = $1 OR path LIKE $1 || '/%'`, path); err != nil {
		return fmt.Errorf("repository.Delete: %w", err)
	}

	return nil
}

// Search ищет комментарии по полнотекстовому запросу и возвращает их вместе с потомками.
func (r *Repository) Search(ctx context.Context, query string) ([]domain.Comment, error) {
	const q = `
		WITH found AS (
			SELECT path
			FROM comments
			WHERE search_vector @@ plainto_tsquery('russian', $1)
		)
		SELECT DISTINCT c.id, c.body, c.depth, c.created_at, c.path
		FROM comments c
		JOIN found f ON c.path = f.path OR c.path LIKE f.path || '/%'
		ORDER BY c.path`

	rows, err := r.db.Pool.Query(ctx, q, query)
	if err != nil {
		return nil, fmt.Errorf("repository.Search query: %w", err)
	}

	defer rows.Close()

	var comments []domain.Comment

	for rows.Next() {
		var (
			c    domain.Comment
			path string
		)

		if scanErr := rows.Scan(&c.ID, &c.Body, &c.Depth, &c.CreatedAt, &path); scanErr != nil {
			return nil, fmt.Errorf("repository.Search scan: %w", scanErr)
		}

		comments = append(comments, c)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("repository.Search rows: %w", err)
	}

	return comments, nil
}
