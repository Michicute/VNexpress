package config

import (
	"os"
)

type Config struct {
	Port                string
	DatabaseURL         string
	JWTSecret           string
	OpenAIAPIKey        string
	OpenAIModel         string
	Kafka_Broker        string
	Kafka_Article_Topic string
	Kafka_Chat_Topic    string
	ClickHouseAddr      string
	ClickHouseDatabase  string
	ClickHouseUser      string
	ClickHousePassword  string
}

func Load() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://vnexpress:vnexpress@localhost:5432/vnexpress_chatbot?sslmode=disable"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-change-me"
	}

	openAIAPIKey := os.Getenv("OPENAI_API_KEY")

	openAIModel := os.Getenv("OPENAI_MODEL")
	if openAIModel == "" {
		openAIModel = "gpt-4.1-mini"
	}

	kafka_Brokers := os.Getenv("KAFKA_BROKERS")
	if kafka_Brokers == "" {
		kafka_Brokers = "localhost:9092"
	}

	kafka_Article_Topic := os.Getenv("KAFKA_ARTICLE_TOPIC")
	if kafka_Article_Topic == "" {
		kafka_Article_Topic = "articles.events"
	}

	kafka_Chat_Topic := os.Getenv("KAFKA_CHAT_TOPIC")
	if kafka_Chat_Topic == "" {
		kafka_Chat_Topic = "chat.events"
	}
	ClickHouseAddr := os.Getenv("CLICKHOUSE_ADDRESS")
	if ClickHouseAddr == "" {
		ClickHouseAddr = "localhost:9000"
	}
	ClickHouseDatabase := os.Getenv("CLICKHOUSE_DATABASE")
	if ClickHouseDatabase == "" {
		ClickHouseDatabase = "default"
	}
	ClickHouseUser := os.Getenv("CLICKHOUSE_USER")
	if ClickHouseUser == "" {
		ClickHouseUser = "default"
	}
	ClickHousePassword := os.Getenv("CLICKHOUSE_PASSWORD")
	if ClickHousePassword == "" {
		ClickHousePassword = "default"
	}

	return Config{
		Port:                port,
		DatabaseURL:         databaseURL,
		JWTSecret:           jwtSecret,
		OpenAIAPIKey:        openAIAPIKey,
		OpenAIModel:         openAIModel,
		Kafka_Broker:        kafka_Brokers,
		Kafka_Article_Topic: kafka_Article_Topic,
		Kafka_Chat_Topic:    kafka_Chat_Topic,
		ClickHouseAddr:      ClickHouseAddr,
		ClickHouseDatabase:  ClickHouseDatabase,
		ClickHouseUser:      ClickHouseUser,
		ClickHousePassword:  ClickHousePassword,
	}
}
