package api

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/Michicute/VNexpress/internal/analytics"
	articlesModule "github.com/Michicute/VNexpress/internal/articles"
	"github.com/Michicute/VNexpress/internal/auth"
	"github.com/Michicute/VNexpress/internal/chat"
	"github.com/Michicute/VNexpress/internal/config"
	"github.com/Michicute/VNexpress/internal/crawler"
	"github.com/Michicute/VNexpress/internal/database"
	"github.com/Michicute/VNexpress/internal/database/sqlc"
	"github.com/Michicute/VNexpress/internal/httpserver"
	"github.com/Michicute/VNexpress/internal/kafka"
	"github.com/Michicute/VNexpress/internal/llm"
	"github.com/Michicute/VNexpress/internal/tools"
	"github.com/Michicute/VNexpress/internal/users"
	"github.com/Michicute/VNexpress/internal/webapp"
)

func Main() {
	cfg := config.Load()

	ctx := context.Background()

	dbpool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer dbpool.Close()
	queries := sqlc.New(dbpool)
	authService := auth.NewService(cfg.JWTSecret)
	authUserService := auth.NewUserService(queries, authService)
	authHandler := auth.NewHandler(queries, authService)
	usersHandler := users.NewHandler(queries, authService)
	articleService := articlesModule.NewService(queries)
	vnCrawler := crawler.NewVnExpressCrawler()
	brokers := strings.Split(cfg.Kafka_Broker, ",")
	article_Topic := cfg.Kafka_Article_Topic
	topic := cfg.Kafka_Article_Topic
	kafkaWriter, err := kafka.NewWriter(kafka.Config{
		Brokers: brokers,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer kafkaWriter.Close()
	articlesHandler := articlesModule.NewHandler(articleService, vnCrawler, kafkaWriter, topic)
	articleTools := tools.NewArticleTools(articleService, vnCrawler, kafkaWriter, article_Topic)
	toolRunner := tools.NewRunner(articleTools)
	llmClient := llm.NewOpenAIClient(cfg.OpenAIAPIKey, cfg.OpenAIModel)
	chatService := chat.NewService(queries, llmClient, toolRunner)
	chatHandler := chat.NewHandler(chatService)
	webHandler := webapp.NewHandler(authService, authUserService, chatService, articleService)
	clickhouseConn, err := analytics.ConnectClickHouse(ctx, analytics.ClickHouseConfig{
		Addr:     cfg.ClickHouseAddr,
		Database: cfg.ClickHouseDatabase,
		Username: cfg.ClickHouseUser,
		Password: cfg.ClickHousePassword,
	})
	if err != nil {
		log.Fatal(err)
	}
	analyticsService := analytics.NewService(clickhouseConn)
	analyticsHandler := analytics.NewAnalyticsHandler(analyticsService)
	defer clickhouseConn.Close()

	router := httpserver.NewRouter(authService, authHandler, usersHandler, articlesHandler, chatHandler, webHandler, analyticsHandler)

	address := ":" + cfg.Port

	fmt.Println("Connected to database.")
	fmt.Println("Server is running on http://localhost" + address)

	err = http.ListenAndServe(address, router)
	if err != nil {
		log.Fatal(err)
	}
}
