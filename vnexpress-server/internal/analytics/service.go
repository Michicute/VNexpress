package analytics

import (
	"context"

	"github.com/ClickHouse/clickhouse-go/v2"
)

type Service struct {
	conn clickhouse.Conn
}

func NewService(conn clickhouse.Conn) *Service {
	return &Service{
		conn: conn,
	}
}

type ArticleMetricByMinute struct {
	MinuteTime   string `json:"minuteTime"`
	Category     string `json:"category"`
	TotalCrawled int64  `json:"totalCrawled"`
	TotalSaved   int64  `json:"totalSaved"`
	EventCount   uint64 `json:"eventCount"`
}

type ArticleMetricSummary struct {
	Category     string `json:"category"`
	TotalCrawled int64  `json:"totalCrawled"`
	TotalSaved   int64  `json:"totalSaved"`
	EventCount   uint64 `json:"eventCount"`
}

type ContentViewMetric struct {
	Category   string `json:"category"`
	ArticleID  int64  `json:"articleID"`
	EventCount uint64 `json:"eventCount"`
}

type ContentCrawlMetric struct {
	MinuteTime string `json:"minuteTime"`
	Category   string `json:"category"`
	ArticleID  int64  `json:"articleID"`
}

func (s *Service) ListArticleMetricsByMinute(ctx context.Context, minute int, limit int) ([]ArticleMetricByMinute, error) {
	rows, err := s.conn.Query(ctx, listArticleMetricsByMinuteInRangeSQL, minute, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []ArticleMetricByMinute{}
	for rows.Next() {
		var item ArticleMetricByMinute

		if err := rows.Scan(
			&item.MinuteTime,
			&item.Category,
			&item.TotalCrawled,
			&item.TotalSaved,
			&item.EventCount,
		); err != nil {
			return nil, err
		}
		items = append(items, item)

	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil

}

func (s *Service) ListArticleMetricsInRange(ctx context.Context, minute int) ([]ArticleMetricSummary, error) {
	rows, err := s.conn.Query(ctx, listArticleMetricsInRangeSQL, minute)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []ArticleMetricSummary{}
	for rows.Next() {
		var item ArticleMetricSummary

		if err := rows.Scan(
			&item.Category,
			&item.TotalCrawled,
			&item.TotalSaved,
			&item.EventCount,
		); err != nil {
			return nil, err
		}
		items = append(items, item)

	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil

}

func (s *Service) ListContentCrawl(ctx context.Context, minute int) ([]ContentCrawlMetric, error) {
	rows, err := s.conn.Query(ctx, listContentCrawlInRangeSQL, minute)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []ContentCrawlMetric{}
	for rows.Next() {
		var item ContentCrawlMetric

		if err := rows.Scan(
			&item.MinuteTime,
			&item.Category,
			&item.ArticleID,
		); err != nil {
			return nil, err
		}
		items = append(items, item)

	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil

}

func (s *Service) ListContentView(ctx context.Context, minute int) ([]ContentViewMetric, error) {
	rows, err := s.conn.Query(ctx, listContentViewInRangeSQL, minute)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []ContentViewMetric{}
	for rows.Next() {
		var item ContentViewMetric

		if err := rows.Scan(
			&item.Category,
			&item.ArticleID,
			&item.EventCount,
		); err != nil {
			return nil, err
		}
		items = append(items, item)

	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil

}
