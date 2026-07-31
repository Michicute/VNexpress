package articles

import (
	"context"
	"errors"
	"time"

	"github.com/Michicute/VNexpress/internal/database/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type Service struct {
	queries *sqlc.Queries
}

type ArticleWithContent struct {
	Article sqlc.Article        `json:"article"`
	Content sqlc.ArticleContent `json:"content"`
}

func NewService(queries *sqlc.Queries) *Service {
	return &Service{
		queries: queries,
	}
}

func (s *Service) SavePreviews(ctx context.Context, previews []ArticlePreview) ([]sqlc.Article, error) {
	articles := make([]sqlc.Article, 0, len(previews))
	for _, preview := range previews {
		row, err := s.queries.UpsertArticle(ctx, sqlc.UpsertArticleParams{
			Title:       preview.Title,
			Summary:     textValue(preview.Summary),
			Author:      textValue(preview.Author),
			Source:      preview.Source,
			Category:    textValue(preview.Category),
			Url:         preview.URL,
			PublishedAt: timestampPtr(preview.PublishedAt),
		})
		if err != nil {
			return nil, err
		}

		articles = append(articles, row)
	}

	return articles, nil
}

func (s *Service) List(ctx context.Context, query string, category string, limit int32) ([]sqlc.Article, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	return s.queries.ListArticles(ctx, sqlc.ListArticlesParams{
		Column1: query,
		Column2: category,
		Limit:   limit,
	})
}

func textValue(value string) pgtype.Text {
	if value == "" {
		return pgtype.Text{}
	}

	return pgtype.Text{
		String: value,
		Valid:  true,
	}
}

func timestampPtr(value *time.Time) pgtype.Timestamptz {
	if value == nil {
		return pgtype.Timestamptz{}
	}

	return pgtype.Timestamptz{
		Time:  *value,
		Valid: true,
	}
}

func (s *Service) SaveContent(ctx context.Context, articleID int64, rawHTML string, cleanHTML string, plainText string) (sqlc.ArticleContent, error) {
	return s.queries.UpsertArticleContent(ctx, sqlc.UpsertArticleContentParams{
		ArticleID: articleID,
		RawHtml:   textValue(rawHTML),
		CleanHtml: cleanHTML,
		PlainText: textValue(plainText),
	})
}

func (s *Service) GetWithContent(ctx context.Context, articleID int64) (ArticleWithContent, bool, error) {
	article, err := s.queries.GetArticle(ctx, articleID)
	if err != nil {
		return ArticleWithContent{}, false, err
	}

	content, err := s.queries.GetArticleContent(ctx, articleID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ArticleWithContent{
				Article: article,
			}, false, nil
		}

		return ArticleWithContent{}, false, err
	}

	return ArticleWithContent{
		Article: article,
		Content: content,
	}, true, nil
}

func (s *Service) ListByDate(ctx context.Context, published_at pgtype.Date, limit int32) ([]sqlc.Article, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	return s.queries.GetArticlesByDate(ctx, sqlc.GetArticlesByDateParams{
		Column1: published_at,
		Limit:   limit,
	})
}

func (s *Service) ListByAuthor(ctx context.Context, author pgtype.Text, limit int32) ([]sqlc.Article, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	return s.queries.GetArticlesByAuthor(ctx, sqlc.GetArticlesByAuthorParams{
		Column1: author,
		Limit:   limit,
	})
}

func (s *Service) ListByCategory(ctx context.Context, category pgtype.Text, limit int32) ([]sqlc.Article, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	return s.queries.GetArticlesByCategory(ctx, sqlc.GetArticlesByCategoryParams{
		Column1: category,
		Limit:   limit,
	})
}

func (s *Service) ListByDateAndCategory(ctx context.Context, category pgtype.Text, published_at pgtype.Date, limit int32) ([]sqlc.Article, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	return s.queries.GetArticlesByDateAndCategory(ctx, sqlc.GetArticlesByDateAndCategoryParams{
		Column1: category,
		Column2: published_at,
		Limit:   limit,
	})
}

func (s *Service) GetByID(ctx context.Context, id int64) (sqlc.Article, error) {
	return s.queries.GetArticleByID(ctx, id)
}

func (s *Service) RecordUserArticleRead(ctx context.Context, userID int64, articleID int64) error {
	_, err := s.queries.UpsertUserArticleRead(ctx, sqlc.UpsertUserArticleReadParams{
		UserID:    userID,
		ArticleID: articleID,
	})
	return err
}

func (s *Service) ListUserReadArticles(ctx context.Context, userID int64, limit int32, offset int32) ([]sqlc.ListUserReadArticlesRow, error) {
	return s.queries.ListUserReadArticles(
		ctx,
		sqlc.ListUserReadArticlesParams{
			UserID: userID,
			Limit:  limit,
			Offset: offset,
		},
	)
}
