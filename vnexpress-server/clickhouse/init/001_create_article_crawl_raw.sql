CREATE TABLE IF NOT EXISTS default.article_crawl_raw(
    minute_time DateTime('UTC'),
    category String,
    crawled_count Int64,
    saved_count Int64,
    occurred_at DateTime('UTC')
)
ENGINE = MergeTree
ORDER BY (minute_time, category)