CREATE TABLE IF NOT EXISTS default.article_content_crawl_raw (
    minute_time DateTime('UTC'),
    article_id Int64,
    source String,
    category String,
    occurred_at DateTime('UTC')
)
ENGINE = MergeTree
ORDER BY (minute_time, article_id);