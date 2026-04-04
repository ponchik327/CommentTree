package repository_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"

	"github.com/ponchik327/CommentTree/internal/domain"
	"github.com/ponchik327/CommentTree/internal/repository"
)

const pathWidth = 5

func newRepo(t *testing.T) *repository.Repository {
	t.Helper()
	truncate(t)
	return repository.New(&pgxdriver.Postgres{Pool: testPool}, pathWidth)
}

// --- Create ---

func TestRepository_CreateRoot(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	c, err := repo.Create(ctx, "root comment", nil)
	require.NoError(t, err)

	assert.Greater(t, c.ID, 0)
	assert.Equal(t, "root comment", c.Body)
	assert.Equal(t, 0, c.Depth)
	assert.False(t, c.CreatedAt.IsZero())
}

func TestRepository_CreateRoot_PathFormat(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	c, err := repo.Create(ctx, "root", nil)
	require.NoError(t, err)

	var path string
	err = testPool.QueryRow(ctx, `SELECT path FROM comments WHERE id = $1`, c.ID).Scan(&path)
	require.NoError(t, err)

	assert.Len(t, path, pathWidth, "root path length must equal pathWidth")
	assert.True(t, strings.HasPrefix(path, "0"), "path must be zero-padded")
}

func TestRepository_CreateChild(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	root, err := repo.Create(ctx, "root", nil)
	require.NoError(t, err)

	child, err := repo.Create(ctx, "child", &root.ID)
	require.NoError(t, err)

	assert.Equal(t, 1, child.Depth)
	assert.Greater(t, child.ID, 0)

	var rootPath, childPath string
	err = testPool.QueryRow(ctx, `SELECT path FROM comments WHERE id = $1`, root.ID).Scan(&rootPath)
	require.NoError(t, err)
	err = testPool.QueryRow(ctx, `SELECT path FROM comments WHERE id = $1`, child.ID).Scan(&childPath)
	require.NoError(t, err)

	assert.True(t, strings.HasPrefix(childPath, rootPath), "child path must start with root path")
}

func TestRepository_CreateChild_InvalidParent(t *testing.T) {
	repo := newRepo(t)

	nonExistent := 99999
	_, err := repo.Create(context.Background(), "orphan", &nonExistent)
	assert.ErrorIs(t, err, domain.ErrInvalidParent)
}

func TestRepository_CreateDeepTree(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	root, err := repo.Create(ctx, "root", nil)
	require.NoError(t, err)
	assert.Equal(t, 0, root.Depth)

	child, err := repo.Create(ctx, "child", &root.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, child.Depth)

	grandchild, err := repo.Create(ctx, "grandchild", &child.ID)
	require.NoError(t, err)
	assert.Equal(t, 2, grandchild.Depth)

	var rootPath, childPath, grandPath string
	_ = testPool.QueryRow(ctx, `SELECT path FROM comments WHERE id = $1`, root.ID).Scan(&rootPath)
	_ = testPool.QueryRow(ctx, `SELECT path FROM comments WHERE id = $1`, child.ID).Scan(&childPath)
	err = testPool.QueryRow(ctx, `SELECT path FROM comments WHERE id = $1`, grandchild.ID).Scan(&grandPath)
	require.NoError(t, err)

	assert.True(t, strings.HasPrefix(grandPath, rootPath))
	assert.True(t, strings.HasPrefix(grandPath, childPath))
}

// --- GetAll ---

func TestRepository_GetAll_Empty(t *testing.T) {
	repo := newRepo(t)

	comments, total, err := repo.GetAll(context.Background(), 1, 10)
	require.NoError(t, err)
	assert.Empty(t, comments)
	assert.Equal(t, 0, total)
}

func TestRepository_GetAll_WithDescendants(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	root1, _ := repo.Create(ctx, "root1", nil)
	root2, _ := repo.Create(ctx, "root2", nil)
	repo.Create(ctx, "child of root1", &root1.ID)
	repo.Create(ctx, "child of root2", &root2.ID)

	comments, total, err := repo.GetAll(ctx, 1, 10)
	require.NoError(t, err)
	assert.Len(t, comments, 4)
	assert.Equal(t, 2, total)
}

func TestRepository_GetAll_Pagination(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	var err error
	for range 15 {
		_, err = repo.Create(ctx, "root", nil)
		require.NoError(t, err)
	}

	page1, total, err := repo.GetAll(ctx, 1, 10)
	require.NoError(t, err)
	assert.Len(t, page1, 10)
	assert.Equal(t, 15, total)

	page2, total2, err := repo.GetAll(ctx, 2, 10)
	require.NoError(t, err)
	assert.Len(t, page2, 5)
	assert.Equal(t, 15, total2)
}

func TestRepository_GetAll_OrderedByPath(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	root, _ := repo.Create(ctx, "root", nil)
	child1, _ := repo.Create(ctx, "child1", &root.ID)
	child2, _ := repo.Create(ctx, "child2", &root.ID)

	comments, _, err := repo.GetAll(ctx, 1, 10)
	require.NoError(t, err)
	require.Len(t, comments, 3)

	ids := []int{comments[0].ID, comments[1].ID, comments[2].ID}
	assert.Equal(t, []int{root.ID, child1.ID, child2.ID}, ids)
}

// --- GetByID ---

func TestRepository_GetByID_WithSubtree(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	root, _ := repo.Create(ctx, "root", nil)
	repo.Create(ctx, "child1", &root.ID)
	repo.Create(ctx, "child2", &root.ID)

	comments, err := repo.GetByID(ctx, root.ID)
	require.NoError(t, err)
	assert.Len(t, comments, 3)
	assert.Equal(t, root.ID, comments[0].ID)
}

func TestRepository_GetByID_NotFound(t *testing.T) {
	repo := newRepo(t)

	_, err := repo.GetByID(context.Background(), 99999)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestRepository_GetByID_LeafNode(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	root, _ := repo.Create(ctx, "root", nil)
	child1, _ := repo.Create(ctx, "child1", &root.ID)
	repo.Create(ctx, "child2", &root.ID)

	comments, err := repo.GetByID(ctx, child1.ID)
	require.NoError(t, err)
	assert.Len(t, comments, 1)
	assert.Equal(t, child1.ID, comments[0].ID)
}

// --- Delete ---

func TestRepository_Delete_Cascade(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	root, _ := repo.Create(ctx, "root", nil)
	repo.Create(ctx, "child1", &root.ID)
	repo.Create(ctx, "child2", &root.ID)

	err := repo.Delete(ctx, root.ID)
	require.NoError(t, err)

	var count int
	testPool.QueryRow(ctx, `SELECT count(*) FROM comments`).Scan(&count)
	assert.Equal(t, 0, count)
}

func TestRepository_Delete_ChildOnly(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	root, _ := repo.Create(ctx, "root", nil)
	child, _ := repo.Create(ctx, "child", &root.ID)

	err := repo.Delete(ctx, child.ID)
	require.NoError(t, err)

	var count int
	testPool.QueryRow(ctx, `SELECT count(*) FROM comments`).Scan(&count)
	assert.Equal(t, 1, count, "only root must remain")
}

func TestRepository_Delete_NotFound(t *testing.T) {
	repo := newRepo(t)

	err := repo.Delete(context.Background(), 99999)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

// --- Search ---

func TestRepository_Search_Found(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	repo.Create(ctx, "привет мир", nil)

	results, err := repo.Search(ctx, "привет")
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, "привет мир", results[0].Body)
}

func TestRepository_Search_NotFound(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	repo.Create(ctx, "привет мир", nil)

	results, err := repo.Search(ctx, "несуществующее")
	require.NoError(t, err)
	assert.Empty(t, results)
}

func TestRepository_Search_ReturnsDescendants(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	root, _ := repo.Create(ctx, "привет мир", nil)
	repo.Create(ctx, "обычный текст", &root.ID)

	results, err := repo.Search(ctx, "привет")
	require.NoError(t, err)
	assert.Len(t, results, 2, "must return root and its descendant")
}

func TestRepository_Search_MultipleMatches(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	repo.Create(ctx, "привет от меня", nil)
	repo.Create(ctx, "привет от вас", nil)
	repo.Create(ctx, "совсем другое", nil)

	results, err := repo.Search(ctx, "привет")
	require.NoError(t, err)
	assert.Len(t, results, 2)
}
