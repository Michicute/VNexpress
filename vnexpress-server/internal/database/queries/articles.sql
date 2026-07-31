-- name: UpsertArticle :one
INSERT INTO articles (
    title,
    summary,
    author,
    source,
    category,
    url,
    published_at,
    crawled_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, now())
ON CONFLICT (url) DO UPDATE
SET title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    author = EXCLUDED.author,
    source = EXCLUDED.source,
    category = EXCLUDED.category,
    published_at = EXCLUDED.published_at,
    crawled_at = now(),
    updated_at = now()
RETURNING id, title, summary, author, source, category, url, published_at, crawled_at, created_at, updated_at;

-- name: ListArticles :many
SELECT id, title, summary, author, source, category, url, published_at, crawled_at, created_at, updated_at
FROM articles
WHERE
    ($1::text = '' OR title ILIKE '%' || $1 || '%' OR summary ILIKE '%' || $1 || '%')
    AND ($2::text = '' OR category = $2)
ORDER BY published_at DESC NULLS LAST, created_at DESC
LIMIT $3;   

-- name: GetArticle :one
SELECT id, title, summary, author, source, category, url, published_at, crawled_at, created_at, updated_at
FROM articles
WHERE id = $1;

-- name: UpsertArticleContent :one
INSERT INTO article_contents (
  article_id,
  raw_html,
  clean_html,
  plain_text
)
VALUES ($1, $2, $3, $4)
ON CONFLICT (article_id) DO UPDATE
SET raw_html = EXCLUDED.raw_html,
    clean_html = EXCLUDED.clean_html,
    plain_text = EXCLUDED.plain_text,
    updated_at = now()
RETURNING id, article_id, raw_html, clean_html, plain_text, created_at, updated_at;

-- name: GetArticleContent :one
SELECT id, article_id, raw_html, clean_html, plain_text, created_at, updated_at
FROM article_contents
WHERE article_id = $1;

-- name: GetArticlesByDate :many
SELECT id, title, summary, author, source, category, url, published_at, crawled_at, created_at, updated_at
FROM articles
WHERE published_at >= $1::date
    AND published_at < $1::date + INTERVAL '1 day'
ORDER BY published_at DESC NULLS LAST, created_at DESC
LIMIT $2;

-- name: GetArticlesByAuthor :many
SELECT id, title, summary, author, source, category, url, published_at, crawled_at, created_at, updated_at
FROM articles
WHERE author ILIKE '%' || $1 || '%'
ORDER BY published_at DESC NULLS LAST, created_at DESC
LIMIT $2;

-- name: GetArticlesByCategory :many
SELECT id, title, summary, author, source, category, url, published_at, crawled_at, created_at, updated_at
FROM articles
WHERE category ILIKE '%' || $1 || '%'
ORDER BY published_at DESC NULLS LAST, created_at DESC
LIMIT $2;

-- name: GetArticlesByDateAndCategory :many
SELECT id, title, summary, author, source, category, url, published_at, crawled_at, created_at, updated_at
FROM articles
WHERE category ILIKE '%' || $1 || '%'
    AND published_at >= $2::date
        AND published_at < $2::date + INTERVAL '1 day'
ORDER BY published_at DESC NULLS LAST, created_at DESC
LIMIT $3;

-- name: GetArticleByID :one
SELECT id, title, summary, author, source, category, url, published_at, crawled_at, created_at, updated_at
FROM articles
WHERE id = $1;

-- name: UpsertUserArticleRead :one
INSERT INTO user_article_reads (user_id, article_id)
VALUES ($1, $2)
ON CONFLICT (user_id, article_id)
DO UPDATE SET
    last_read_at = now(),
    read_count = user_article_reads.read_count + 1
RETURNING id, user_id, article_id, first_read_at, last_read_at, read_count;

-- name: ListUserReadArticles :many
SELECT
    a.id,
    a.title,
    a.summary,
    a.author,
    a.source,
    a.category,
    a.url,
    a.published_at,
    a.crawled_at,
    a.created_at,
    a.updated_at,
    uar.first_read_at,
    uar.last_read_at,
    uar.read_count
FROM user_article_reads uar
JOIN articles a ON a.id = uar.article_id
WHERE uar.user_id = $1
ORDER BY uar.last_read_at DESC
LIMIT $2 OFFSET $3;