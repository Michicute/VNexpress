package tools

import "github.com/Michicute/VNexpress/internal/llm"

func OpenAITools() []llm.Tool {
	return []llm.Tool{
		{
			Type: "function",
			Function: llm.ToolFunction{
				Name:        "crawl_latest_articles",
				Description: "Crawl latest VnExpress RSS articles and save them to the database.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"limit": map[string]any{
							"type":        "integer",
							"description": "Maximum number of latest articles to crawl.",
						},
					},
					"required": []string{},
				},
			},
		},
		{
			Type: "function",
			Function: llm.ToolFunction{
				Name:        "search_articles",
				Description: "Search articles already stored in the database by keyword, category, and limit.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"query": map[string]any{
							"type":        "string",
							"description": "Search keyword, for example AI, kinh tế, bóng đá.",
						},
						"category": map[string]any{
							"type":        "string",
							"description": "Article category, optional.",
						},
						"limit": map[string]any{
							"type":        "integer",
							"description": "Maximum number of articles.",
						},
					},
					"required": []string{},
				},
			},
		},
		{
			Type: "function",
			Function: llm.ToolFunction{
				Name:        "get_article_content",
				Description: "Get full article content by article ID. Crawl it first if content is not available.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"articleId": map[string]any{
							"type":        "integer",
							"description": "Article ID from search results.",
						},
					},
					"required": []string{"articleId"},
				},
			},
		},
		{
			Type: "function",
			Function: llm.ToolFunction{
				Name:        "get_articles_by_date",
				Description: "Get a list of articles already stored in the database by date and limit.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"published_at": map[string]any{
							"type":        "string",
							"description": "Search for the articles with given published date.",
						},
						"limit": map[string]any{
							"type":        "integer",
							"description": "Maximum number of articles.",
						},
					},
					"required": []string{"published_at"},
				},
			},
		},
		{
			Type: "function",
			Function: llm.ToolFunction{
				Name:        "get_articles_by_author",
				Description: "Get a list of articles already stored in the database by author name and limit.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"author": map[string]any{
							"type":        "string",
							"description": "Search for the articles with given author's name.",
						},
						"limit": map[string]any{
							"type":        "integer",
							"description": "Maximum number of articles.",
						},
					},
					"required": []string{"author"},
				},
			},
		},
		{
			Type: "function",
			Function: llm.ToolFunction{
				Name:        "get_articles_by_date_and_category",
				Description: "Get a list of articles already stored in the database by published date, category and limit.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"category": map[string]any{
							"type":        "string",
							"description": "Search for the articles with given category.",
						},
						"published_at": map[string]any{
							"type":        "string",
							"description": "Search for the articles with given published date.",
						},
						"limit": map[string]any{
							"type":        "integer",
							"description": "Maximum number of articles.",
						},
					},
					"required": []string{"category", "published_at"},
				},
			},
		},
		{
			Type: "function",
			Function: llm.ToolFunction{
				Name:        "get_articles_by_category",
				Description: "Get a list of articles already stored in the database by category.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"category": map[string]any{
							"type":        "string",
							"description": "Search for the articles with given category.",
						},
						"limit": map[string]any{
							"type":        "integer",
							"description": "Maximum number of articles.",
						},
					},
					"required": []string{"category"},
				},
			},
		},
		{
			Type: "function",
			Function: llm.ToolFunction{
				Name:        "get_article_by_article_id",
				Description: "Get an article already stored in the database by article's id.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"articleId": map[string]any{
							"type":        "integer",
							"description": "Search for the articles with given article's id.",
						},
					},
					"required": []string{"articleId"},
				},
			},
		},
	}
}
