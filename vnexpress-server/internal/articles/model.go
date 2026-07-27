package articles

import "time"

type ArticlePreview struct {
	Title       string
	Summary     string
	Author      string
	Source      string
	Category    string
	URL         string
	PublishedAt *time.Time
}
