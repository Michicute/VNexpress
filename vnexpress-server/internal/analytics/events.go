package analytics

import (
	"time"
)

const EventTypeArticlesCrawled = "articles_crawled"

type ArticleCrawledEvent struct {
	EventType    string    `json:"eventType"`
	Source       string    `json:"source"`
	Category     string    `json:"category"`
	CrawledCount int       `json:"crawledCount"`
	SavedCount   int       `json:"savedCount"`
	OccurredAt   time.Time `json:"occurredAt"`
	RequestLimit int       `json:"requestLimit"`
}

func NewArticleCrawledEvent(source string, category string, crawledCount int, savedCount int, requestLimit int) ArticleCrawledEvent {
	return ArticleCrawledEvent{
		EventType:    EventTypeArticlesCrawled,
		Source:       source,
		Category:     category,
		CrawledCount: crawledCount,
		SavedCount:   savedCount,
		OccurredAt:   time.Now().UTC(),
		RequestLimit: requestLimit,
	}
}

const EventTypeContentsCrawled = "contents_crawled"

type ContentsCrawledEvent struct {
	EventType  string    `json:"eventType"`
	ArticleID  int64     `json:"articleID"`
	Source     string    `json:"source"`
	Category   string    `json:"category"`
	OccurredAt time.Time `json:"occurredAt"`
}

func NewContentCrawledEvent(source string, category string, articleID int64) ContentsCrawledEvent {
	return ContentsCrawledEvent{
		EventType:  EventTypeContentsCrawled,
		ArticleID:  articleID,
		Source:     source,
		Category:   category,
		OccurredAt: time.Now().UTC(),
	}
}

const EventTypeContentsViewed = "contents_viewed"

type ContentsViewedEvent struct {
	EventType  string    `json:"eventType"`
	ArticleID  int64     `json:"articleID"`
	Source     string    `json:"source"`
	Category   string    `json:"category"`
	OccurredAt time.Time `json:"occurredAt"`
}

func NewContentViewedEvent(source string, category string, articleID int64) ContentsViewedEvent {
	return ContentsViewedEvent{
		EventType:  EventTypeContentsViewed,
		ArticleID:  articleID,
		Source:     source,
		Category:   category,
		OccurredAt: time.Now().UTC(),
	}
}
