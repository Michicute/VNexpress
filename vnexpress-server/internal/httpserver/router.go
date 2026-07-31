package httpserver

import (
	"net/http"

	"github.com/Michicute/VNexpress/internal/analytics"
	articlesModule "github.com/Michicute/VNexpress/internal/articles"
	"github.com/Michicute/VNexpress/internal/auth"
	"github.com/Michicute/VNexpress/internal/chat"
	"github.com/Michicute/VNexpress/internal/users"
	"github.com/Michicute/VNexpress/internal/webapp"
)

func NewRouter(
	authService *auth.Service,
	authHandler *auth.Handler,
	usersHandler *users.Handler,
	articlesHandler *articlesModule.Handler,
	chatHandler *chat.Handler,
	webHandler *webapp.Handler,
	analyticsHandler *analytics.AnalyticsHandler,
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", HealthHandler)
	mux.HandleFunc("POST /auth/login", authHandler.Login)
	mux.HandleFunc("POST /dev/seed-admin", authHandler.SeedAdmin)

	mux.HandleFunc("GET /auth/me", auth.RequireAuth(authService, authHandler.Me))

	mux.HandleFunc("GET /admin/users", auth.RequireAuth(authService, auth.RequireRole("ADMIN", usersHandler.List)))
	mux.HandleFunc("POST /admin/users", auth.RequireAuth(authService, auth.RequireRole("ADMIN", usersHandler.Create)))
	mux.HandleFunc("POST /articles/crawl/latest",
		auth.RequireAuth(authService, articlesHandler.CrawlLatest),
	)

	mux.HandleFunc("GET /articles",
		auth.RequireAuth(authService, articlesHandler.List),
	)
	mux.HandleFunc("GET /articles/", auth.RequireAuth(authService, articlesHandler.Get))
	mux.HandleFunc("GET /read/articles/",
		webHandler.RequireWebAuth(articlesHandler.ReadPage),
	)
	mux.HandleFunc("POST /chat/sessions",
		auth.RequireAuth(authService, chatHandler.CreateSession),
	)

	mux.HandleFunc("GET /chat/sessions",
		auth.RequireAuth(authService, chatHandler.ListSessions),
	)

	mux.HandleFunc("GET /chat/sessions/",
		auth.RequireAuth(authService, chatHandler.ListMessages),
	)

	mux.HandleFunc("POST /chat/sessions/",
		auth.RequireAuth(authService, chatHandler.SendMessage),
	)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	mux.HandleFunc("GET /login", webHandler.LoginPage)
	mux.HandleFunc("POST /login", webHandler.LoginSubmit)
	mux.HandleFunc("GET /chat", webHandler.ChatPage)
	mux.HandleFunc("POST /chat/messages", webHandler.ChatSubmit)
	mux.HandleFunc("GET /admin-ui/users", webHandler.AdminUsersPage)
	mux.HandleFunc("POST /admin-ui/users", webHandler.AdminCreateUser)
	mux.HandleFunc("GET /logout", webHandler.Logout)
	mux.HandleFunc("GET /chat/new", webHandler.ChatNew)
	mux.HandleFunc("GET /chat-ui/sessions/", webHandler.ChatSwitchSession)
	mux.HandleFunc("POST /chat-ui/sessions/{id}/delete", webHandler.ChatDeleteSession)
	mux.HandleFunc("GET /analytics/articles/overview", webHandler.RequireWebAuth(analyticsHandler.Overview))
	mux.HandleFunc("GET /analytics/articles/by-minute", webHandler.RequireWebAuth(analyticsHandler.ByMinute))
	mux.HandleFunc("GET /analytics/articles/content-crawl", webHandler.RequireWebAuth(analyticsHandler.ContentCrawl))
	mux.HandleFunc("GET /analytics/articles/content-view", webHandler.RequireWebAuth(analyticsHandler.ContentView))
	mux.HandleFunc("GET /analytics", webHandler.RequireWebAuth(webHandler.GetAnalyticPage))
	mux.HandleFunc("GET /read-history", webHandler.RequireWebAuth(webHandler.GetListUserReadArticles))
	return mux
}
