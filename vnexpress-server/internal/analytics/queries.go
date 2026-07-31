package analytics

const listArticleMetricsByMinuteInRangeSQL = `
SELECT
    formatDateTime(toTimeZone(minute_time, 'Asia/Ho_Chi_Minh'), '%Y-%m-%d %H:%i:%S') AS minute_time,
    category,
    sum(crawled_count) AS total_crawled,
    sum(saved_count) AS total_saved,
    count() AS event_count
FROM default.article_crawl_raw
WHERE occurred_at >= now() - toIntervalMinute(?)
GROUP BY minute_time, category
ORDER BY minute_time DESC
LIMIT ?
`

const listArticleMetricsInRangeSQL = `
SELECT
    category,
    sum(crawled_count) AS total_crawled,
    sum(saved_count) AS total_saved,
    count() AS event_count
FROM default.article_crawl_raw
WHERE occurred_at >= now() - toIntervalMinute(?)
GROUP BY category
`

const listContentCrawlInRangeSQL = `
SELECT
    formatDateTime(toTimeZone(minute_time, 'Asia/Ho_Chi_Minh'), '%Y-%m-%d %H:%i:%S') AS minute_time,
    category,
    article_id
FROM default.article_content_crawl_raw
WHERE occurred_at >= now() - toIntervalMinute(?)
GROUP BY minute_time, category, article_id
ORDER BY minute_time DESC
`

const listContentViewInRangeSQL = `
SELECT
    category,
    article_id,
    count() AS event_count
FROM default.article_read_raw
WHERE occurred_at >= now() - toIntervalMinute(?)
GROUP BY category, article_id
ORDER BY event_count DESC
`
