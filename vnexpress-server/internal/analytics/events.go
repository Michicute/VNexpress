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
