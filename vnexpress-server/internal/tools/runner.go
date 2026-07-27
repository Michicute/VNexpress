package tools

import (
	"context"
	"encoding/json"
	"errors"
)

type Runner struct {
	articleTools *ArticleTools
}

func NewRunner(articleTools *ArticleTools) *Runner {
	return &Runner{
		articleTools: articleTools,
	}
}

func (r *Runner) Run(ctx context.Context, name string, rawArgs string) (any, error) {
	switch name {
	case "crawl_latest_articles":
		var args CrawlLatestArticlesArgs
		if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
			return nil, err
		}
		return r.articleTools.CrawlLatestArticles(ctx, args)

	case "search_articles":
		var args SearchArticlesArgs
		if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
			return nil, err
		}
		return r.articleTools.SearchArticles(ctx, args)

	case "get_article_content":
		var args GetArticleContentArgs
		if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
			return nil, err
		}
		return r.articleTools.GetArticleContent(ctx, args)

	case "get_articles_by_date":
		var args GetArticlesByDateParams
		if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
			return nil, err
		}
		return r.articleTools.GetArticlesByDate(ctx, args)

	case "get_articles_by_author":
		var args GetArticlesByAuthorParams
		if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
			return nil, err
		}
		return r.articleTools.GetArticlesByAuthor(ctx, args)

	case "get_articles_by_date_and_category":
		var args GetArticlesByDateAndCategoryParams
		if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
			return nil, err
		}
		return r.articleTools.GetArticlesByDateAndCategory(ctx, args)

	case "get_articles_by_category":
		var args GetArticlesByCategoryParams
		if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
			return nil, err
		}
		return r.articleTools.GetArticlesByCategory(ctx, args)

	case "get_article_by_article_id":
		var args GetArticleByIDParam
		if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
			return nil, err
		}
		return r.articleTools.GetArticleByID(ctx, args)

	default:
		return nil, errors.New("unknown tool: " + name)
	}
}
