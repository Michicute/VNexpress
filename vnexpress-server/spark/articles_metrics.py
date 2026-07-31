from pyspark.sql import SparkSession
from pyspark.sql.functions import *
from pyspark.sql.types import *
import os

KAFKA_BOOTSTRAP_SERVERS = os.getenv("KAFKA_BOOTSTRAP_SERVERS", "localhost:9092")
KAFKA_ARTICLE_TOPIC = os.getenv("KAFKA_ARTICLE_TOPIC", "articles.events")

spark = SparkSession.builder.appName("PySpark streaming with Kafka").getOrCreate()

stream_detail_df = spark.readStream \
            .format("kafka") \
                .option("kafka.bootstrap.servers", KAFKA_BOOTSTRAP_SERVERS) \
                    .option("subscribe", KAFKA_ARTICLE_TOPIC) \
                        .option("startingOffsets", "latest") \
                            .load()

event_schema = StructType([
    StructField("eventType", StringType()),
    StructField("source", StringType()),
    StructField("category", StringType()),
    StructField("articleID", LongType()),
    StructField("crawledCount", IntegerType()),
    StructField("savedCount", IntegerType()),
    StructField("requestLimit", IntegerType()),
    StructField("occurredAt", TimestampType()),
])
parsed_df = stream_detail_df.select(from_json(col("value").cast("string"), event_schema).alias("event"))

event_df = parsed_df.select("event.*")


# df_minute = event_df.withColumn("minute_time", 
#                                 date_format(date_trunc("minute", col("occurredAt")), "yyyy-MM-dd HH:mm:ss"))

# df_group = df_minute.groupBy("minute_time", "category")

# minute_df = df_group.agg(
#     first("crawledCount").alias("crawled_count"),
#     first("savedCount").alias("saved_count"),
#     first("occurredAt").alias("occurred_at")
# )

CLICKHOUSE_HOST=os.getenv("CLICKHOUSE_HOST", "127.0.0.1")
CLICKHOUSE_PORT=os.getenv("CLICKHOUSE_PORT", "8123")
CLICKHOUSE_USER=os.getenv("CLICKHOUSE_USER", "default")
CLICKHOUSE_PASSWORD=os.getenv("CLICKHOUSE_PASSWORD", "default")
CLICKHOUSE_URL = ("jdbc:clickhouse://" + CLICKHOUSE_HOST + ":" + CLICKHOUSE_PORT + "/default?jdbc_ignore_unsupported_values=true")

def write_to_clickhouse(df, table_name):
    df.write \
        .format("jdbc") \
        .mode("append") \
        .option("driver", "com.clickhouse.jdbc.ClickHouseDriver") \
        .option("url", CLICKHOUSE_URL) \
        .option("user", CLICKHOUSE_USER) \
        .option("password", CLICKHOUSE_PASSWORD) \
        .option("dbtable", table_name) \
        .option("isolationLevel", "NONE") \
        .save()

def foreach_batch_function(df, epoch_id):
    article_crawl_raw = df.where(col("eventType") == "articles_crawled").select(
        date_trunc("minute", col("occurredAt")).alias("minute_time"),
        col("category"),
        col("crawledCount").cast("long").alias("crawled_count"),
        col("savedCount").cast("long").alias("saved_count"),
        col("occurredAt").alias("occurred_at")
    )

    content_crawl_raw = df.where(col("eventType") == "contents_crawled").select(
        date_trunc("minute", col("occurredAt")).alias("minute_time"),
        col("articleID").cast("long").alias("article_id"),
        col("source"),
        col("category"),
        col("occurredAt").alias("occurred_at")
    )

    content_view_raw = df.where(col("eventType") == "contents_viewed").select(
        date_trunc("minute", col("occurredAt")).alias("minute_time"),
        col("articleID").cast("long").alias("article_id"),
        col("source"),
        col("category"),
        col("occurredAt").alias("occurred_at")
    )

    write_to_clickhouse(article_crawl_raw, "default.article_crawl_raw")
    write_to_clickhouse(content_crawl_raw, "default.article_content_crawl_raw")
    write_to_clickhouse(content_view_raw, "default.article_read_raw")

query = event_df.writeStream \
    .foreachBatch(foreach_batch_function) \
    .outputMode("append") \
    .option("checkpointLocation", "/tmp/vnexpress-spark-checkpoints/article-events") \
    .start()

query.awaitTermination()