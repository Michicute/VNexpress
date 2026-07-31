package tools

import (
	"context"
	"strconv"
	"time"

	"github.com/Michicute/VNexpress/internal/analytics"
	"github.com/Michicute/VNexpress/internal/articles"
	"github.com/Michicute/VNexpress/internal/crawler"
	"github.com/Michicute/VNexpress/internal/database/sqlc"
	"github.com/Michicute/VNexpress/internal/kafka"
	"github.com/jackc/pgx/v5/pgtype"
)

type ArticleTools struct {
	articleService *articles.Service
	vnCrawler      *crawler.VnExpressCrawler
	kafkaWriter    *kafka.Writer
	articleTopic   string
}

func NewArticleTools(articleService *articles.Service, vnCrawler *crawler.VnExpressCrawler, kafkaWriter *kafka.Writer, articleTopic string) *ArticleTools {
	return &ArticleTools{
		articleService: articleService,
		vnCrawler:      vnCrawler,
		kafkaWriter:    kafkaWriter,
		articleTopic:   articleTopic,
	}
}

type SearchArticlesArgs struct {
	Query    string `json:"query"`
	Category string `json:"category"`
	Limit    int32  `json:"limit"`
}

type SearchArticlesResult struct {
	Articles []sqlc.Article `json:"articles"`
}

func (t *ArticleTools) SearchArticles(ctx context.Context, args SearchArticlesArgs) (SearchArticlesResult, error) {
	articles, err := t.articleService.List(ctx, args.Query, args.Category, args.Limit)
	if err != nil {
		return SearchArticlesResult{}, err
	}

	if articles == nil {
		articles = []sqlc.Article{}
	}

	return SearchArticlesResult{
		Articles: articles,
	}, nil
}

type CrawlLatestArticlesArgs struct {
	Limit int32 `json:"limit"`
}

func (t *ArticleTools) CrawlLatestArticles(ctx context.Context, args CrawlLatestArticlesArgs) (SearchArticlesResult, error) {
	previews, err := t.vnCrawler.FetchLatest(ctx)
	if err != nil {
		return SearchArticlesResult{}, err
	}

	if args.Limit <= 0 || args.Limit > int32(len(previews)) {
		args.Limit = int32(len(previews))
	}

	selected := previews[:args.Limit]

	articlePreviews := make([]articles.ArticlePreview, 0, len(selected))
	for _, item := range selected {
		articlePreviews = append(articlePreviews, articles.ArticlePreview{
			Title:       item.Title,
			Summary:     item.Summary,
			Author:      item.Author,
			Source:      item.Source,
			Category:    item.Category,
			URL:         item.URL,
			PublishedAt: item.PublishedAt,
		})
	}

	saved, err := t.articleService.SavePreviews(ctx, articlePreviews)
	if err != nil {
		return SearchArticlesResult{}, err
	}

	if saved == nil {
		saved = []sqlc.Article{}
	}

	event := analytics.NewArticleCrawledEvent(
		"vnexpress",
		"latest",
		len(selected),
		len(saved),
		int(args.Limit),
	)

	err = t.kafkaWriter.WriteJSON(
		ctx,
		t.articleTopic,
		analytics.EventTypeArticlesCrawled,
		event,
	)
	if err != nil {
		return SearchArticlesResult{}, err
	}

	return SearchArticlesResult{
		Articles: saved,
	}, nil
}

type GetArticleContentArgs struct {
	ArticleID int64 `json:"articleId"`
}

type GetArticleContentResult struct {
	Article sqlc.Article        `json:"article"`
	Content sqlc.ArticleContent `json:"content"`
	ReadURL string              `json:"readUrl"`
}

func (t *ArticleTools) GetArticleContent(ctx context.Context, args GetArticleContentArgs) (GetArticleContentResult, error) {
	result, hasContent, err := t.articleService.GetWithContent(ctx, args.ArticleID)
	if err != nil {
		return GetArticleContentResult{}, err
	}

	if !hasContent {
		crawled, err := t.vnCrawler.FetchArticleContent(ctx, result.Article.Url)
		if err != nil {
			return GetArticleContentResult{}, err
		}

		content, err := t.articleService.SaveContent(
			ctx,
			result.Article.ID,
			crawled.RawHTML,
			crawled.CleanHTML,
			crawled.PlainText,
		)
		if err != nil {
			return GetArticleContentResult{}, err
		}

		result.Content = content

		event := analytics.NewContentCrawledEvent(
			"vnexpress",
			"latest",
			result.Article.ID,
		)
		err = t.kafkaWriter.WriteJSON(
			ctx,
			t.articleTopic,
			analytics.EventTypeContentsCrawled,
			event,
		)
	}

	return GetArticleContentResult{
		Article: result.Article,
		Content: result.Content,
		ReadURL: "/read/articles/" + strconv.FormatInt(result.Article.ID, 10),
	}, nil
}

type GetArticlesByDateParams struct {
	Date  string `json:"published_at"`
	Limit int32  `json:"limit"`
}

func (t *ArticleTools) GetArticlesByDate(ctx context.Context, args GetArticlesByDateParams) (SearchArticlesResult, error) {
	parsedDate, err := time.Parse("2006-01-02", args.Date)
	if err != nil {
		return SearchArticlesResult{}, err
	}

	date := pgtype.Date{
		Time:  parsedDate,
		Valid: args.Date != "",
	}

	articles, err := t.articleService.ListByDate(ctx, date, args.Limit)
	if err != nil {
		return SearchArticlesResult{}, err
	}

	if articles == nil {
		articles = []sqlc.Article{}
	}

	return SearchArticlesResult{
		Articles: articles,
	}, nil
}

type GetArticlesByAuthorParams struct {
	Author string `json:"author"`
	Limit  int32  `json:"limit"`
}

func (t *ArticleTools) GetArticlesByAuthor(ctx context.Context, args GetArticlesByAuthorParams) (SearchArticlesResult, error) {
	author := pgtype.Text{
		String: args.Author,
		Valid:  args.Author != "",
	}

	articles, err := t.articleService.ListByAuthor(ctx, author, args.Limit)
	if err != nil {
		return SearchArticlesResult{}, err
	}

	if articles == nil {
		articles = []sqlc.Article{}
	}

	return SearchArticlesResult{
		Articles: articles,
	}, nil
}

type GetArticlesByCategoryParams struct {
	Category string `json:"category"`
	Limit    int32  `json:"limit"`
}

func (t *ArticleTools) GetArticlesByCategory(ctx context.Context, args GetArticlesByCategoryParams) (SearchArticlesResult, error) {
	category := pgtype.Text{
		String: args.Category,
		Valid:  args.Category != "",
	}

	articles, err := t.articleService.ListByCategory(ctx, category, args.Limit)
	if err != nil {
		return SearchArticlesResult{}, err
	}

	if articles == nil {
		articles = []sqlc.Article{}
	}

	return SearchArticlesResult{
		Articles: articles,
	}, nil
}

type GetArticlesByDateAndCategoryParams struct {
	Category string `json:"category"`
	Date     string `json:"published_at"`
	Limit    int32  `json:"limit"`
}

func (t *ArticleTools) GetArticlesByDateAndCategory(ctx context.Context, args GetArticlesByDateAndCategoryParams) (SearchArticlesResult, error) {
	category := pgtype.Text{
		String: args.Category,
		Valid:  args.Category != "",
	}

	parsedDate, err := time.Parse("2006-01-02", args.Date)
	if err != nil {
		return SearchArticlesResult{}, err
	}

	date := pgtype.Date{
		Time:  parsedDate,
		Valid: args.Date != "",
	}

	articles, err := t.articleService.ListByDateAndCategory(ctx, category, date, args.Limit)
	if err != nil {
		return SearchArticlesResult{}, err
	}

	if articles == nil {
		articles = []sqlc.Article{}
	}

	return SearchArticlesResult{
		Articles: articles,
	}, nil
}

type SearchArticleResult struct {
	Article sqlc.Article `json:"article"`
}

type GetArticleByIDParam struct {
	ArticleID int64 `json:"articleId"`
}

func (t *ArticleTools) GetArticleByID(ctx context.Context, args GetArticleByIDParam) (SearchArticleResult, error) {
	article, err := t.articleService.GetByID(ctx, args.ArticleID)
	if err != nil {
		return SearchArticleResult{}, err
	}

	return SearchArticleResult{
		Article: article,
	}, nil
}
