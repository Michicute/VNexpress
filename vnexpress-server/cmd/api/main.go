package api

import (
	"context"
	"fmt"
	"log"
	"net/http"

	articlesModule "github.com/Michicute/VNexpress/internal/articles"
	"github.com/Michicute/VNexpress/internal/auth"
	"github.com/Michicute/VNexpress/internal/chat"
	"github.com/Michicute/VNexpress/internal/config"
	"github.com/Michicute/VNexpress/internal/crawler"
	"github.com/Michicute/VNexpress/internal/database"
	"github.com/Michicute/VNexpress/internal/database/sqlc"
	"github.com/Michicute/VNexpress/internal/httpserver"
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
	articlesHandler := articlesModule.NewHandler(articleService, vnCrawler)
	articleTools := tools.NewArticleTools(articleService, vnCrawler)
	toolRunner := tools.NewRunner(articleTools)
	llmClient := llm.NewOpenAIClient(cfg.OpenAIAPIKey, cfg.OpenAIModel)
	chatService := chat.NewService(queries, llmClient, toolRunner)
	chatHandler := chat.NewHandler(chatService)
	webHandler := webapp.NewHandler(authService, authUserService, chatService)

	router := httpserver.NewRouter(authService, authHandler, usersHandler, articlesHandler, chatHandler, webHandler)

	address := ":" + cfg.Port

	fmt.Println("Connected to database.")
	fmt.Println("Server is running on http://localhost" + address)

	err = http.ListenAndServe(address, router)
	if err != nil {
		log.Fatal(err)
	}
}
