package webapp

import (
	"html/template"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/Michicute/VNexpress/internal/articles"
	"github.com/Michicute/VNexpress/internal/auth"
	"github.com/Michicute/VNexpress/internal/chat"
	"github.com/Michicute/VNexpress/internal/database/sqlc"
)

type Handler struct {
	authService     *auth.Service
	authUserService *auth.UserService
	chatService     *chat.Service
	templates       *template.Template
	articleService  *articles.Service
}

func NewHandler(authService *auth.Service, authUserService *auth.UserService, chatService *chat.Service, articleService *articles.Service) *Handler {
	templates := template.Must(template.ParseGlob("web/templates/*.html"))

	return &Handler{
		authService:     authService,
		authUserService: authUserService,
		chatService:     chatService,
		templates:       templates,
		articleService:  articleService,
	}
}

type loginPageData struct {
	Error string
}

func (h *Handler) LoginPage(w http.ResponseWriter, r *http.Request) {
	_ = h.templates.ExecuteTemplate(w, "login.html", loginPageData{})
}

func (h *Handler) LoginSubmit(w http.ResponseWriter, r *http.Request) {
	email := r.FormValue("email")
	password := r.FormValue("password")

	result, err := h.authUserService.Login(r.Context(), email, password)
	if err != nil {
		_ = h.templates.ExecuteTemplate(w, "login.html", loginPageData{
			Error: "Email hoặc mật khẩu không đúng.",
		})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    result.AccessToken,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	sessions, err := h.chatService.ListSessions(r.Context(), result.UserID)
	if err != nil {
		http.Error(w, "failed to list sessions", http.StatusInternalServerError)
		return
	}
	if len(sessions) > 0 {
		h.setCurrentSessionCookie(w, sessions[0].ID)
	} else {
		session, err := h.chatService.CreateSession(r.Context(), result.UserID, "Đọc báo VnExpress")
		if err != nil {
			http.Error(w, "failed to create chat session", http.StatusInternalServerError)
			return
		}
		h.setCurrentSessionCookie(w, session.ID)
	}
	http.Redirect(w, r, "/chat", http.StatusFound)
}

type chatPageData struct {
	CurrentUser auth.CurrentUser
	Sessions    []sessionView
	Messages    []messageView
}

type sessionView struct {
	ID       int64
	Title    string
	IsActive bool
}

type messageView struct {
	Role        string
	RoleLabel   string
	Content     string
	ContentHTML template.HTML
}

type listReadPageData struct {
	CurrentUser auth.CurrentUser
	Items       []sqlc.ListUserReadArticlesRow
}

func (h *Handler) ChatPage(w http.ResponseWriter, r *http.Request) {
	user, ok := h.currentUser(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	sessionID, ok := h.currentSessionID(r)
	if !ok {
		session, err := h.chatService.CreateSession(r.Context(), user.ID, "Đọc báo VnExpress")
		if err != nil {
			http.Error(w, "failed to create chat session", http.StatusInternalServerError)
			return
		}

		h.setCurrentSessionCookie(w, session.ID)
		http.Redirect(w, r, "/chat", http.StatusFound)
		return
	}

	if _, err := h.chatService.GetSession(r.Context(), sessionID, user.ID); err != nil {
		session, err := h.chatService.CreateSession(r.Context(), user.ID, "Đọc báo VnExpress")
		if err != nil {
			http.Error(w, "failed to create chat session", http.StatusInternalServerError)
			return
		}

		h.setCurrentSessionCookie(w, session.ID)
		http.Redirect(w, r, "/chat", http.StatusFound)
		return
	}

	h.renderChatPage(w, r, user, sessionID)
}

func (h *Handler) setCurrentSessionCookie(w http.ResponseWriter, sessionID int64) {
	http.SetCookie(w, &http.Cookie{
		Name:     "chat_session_id",
		Value:    strconv.FormatInt(sessionID, 10),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) ChatSubmit(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.currentUser(r); !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	sessionID, ok := h.currentSessionID(r)
	if !ok {
		http.Redirect(w, r, "/chat", http.StatusFound)
		return
	}

	user, ok := h.currentUser(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	if _, err := h.chatService.GetSession(r.Context(), sessionID, user.ID); err != nil {
		http.Error(w, "chat session not found", http.StatusNotFound)
		return
	}

	content := r.FormValue("content")
	if content == "" {
		http.Redirect(w, r, "/chat", http.StatusFound)
		return
	}

	existingMessages, err := h.chatService.ListMessages(r.Context(), sessionID)
	if err != nil {
		http.Error(w, "failed to list messages", http.StatusInternalServerError)
		return
	}

	if _, err := h.chatService.AddMessage(r.Context(), sessionID, "user", content, "", nil); err != nil {
		http.Error(w, "failed to save user message", http.StatusInternalServerError)
		return
	}

	if len(existingMessages) == 0 {
		_ = h.chatService.UpdateSessionTitle(
			r.Context(),
			sessionID,
			user.ID,
			titleFromMessage(content),
		)
	}

	if _, err := h.chatService.ReplyWithTools(r.Context(), sessionID); err != nil {
		http.Error(w, "failed to reply", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/chat", http.StatusFound)
}

func (h *Handler) currentSessionID(r *http.Request) (int64, bool) {
	cookie, err := r.Cookie("chat_session_id")
	if err != nil {
		return 0, false
	}

	sessionID, err := strconv.ParseInt(cookie.Value, 10, 64)
	if err != nil {
		return 0, false
	}

	return sessionID, true
}

func (h *Handler) currentUser(r *http.Request) (auth.CurrentUser, bool) {
	cookie, err := r.Cookie("access_token")
	if err != nil {
		return auth.CurrentUser{}, false
	}

	claims, err := h.authService.ParseAccessToken(cookie.Value)
	if err != nil {
		return auth.CurrentUser{}, false
	}

	return auth.CurrentUser{
		ID:    claims.UserID,
		Email: claims.Email,
		Role:  claims.Role,
	}, true
}

type adminUsersPageData struct {
	Users   []auth.UserView
	Error   string
	Success string
}

func (h *Handler) AdminUsersPage(w http.ResponseWriter, r *http.Request) {
	user, ok := h.currentUser(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	if user.Role != "ADMIN" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	users, err := h.authUserService.ListUsers(r.Context())
	if err != nil {
		_ = h.templates.ExecuteTemplate(w, "admin_users.html", adminUsersPageData{
			Error: "Không thể tải danh sách users.",
		})
		return
	}

	_ = h.templates.ExecuteTemplate(w, "admin_users.html", adminUsersPageData{
		Users: users,
	})
}

func (h *Handler) AdminCreateUser(w http.ResponseWriter, r *http.Request) {
	user, ok := h.currentUser(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	if user.Role != "ADMIN" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")
	role := r.FormValue("role")

	if role != "ADMIN" && role != "USER" {
		role = "USER"
	}

	if email == "" || password == "" {
		users, _ := h.authUserService.ListUsers(r.Context())
		_ = h.templates.ExecuteTemplate(w, "admin_users.html", adminUsersPageData{
			Users: users,
			Error: "Email và password là bắt buộc.",
		})
		return
	}

	_, err := h.authUserService.CreateUser(r.Context(), email, password, role)
	if err != nil {
		users, _ := h.authUserService.ListUsers(r.Context())
		_ = h.templates.ExecuteTemplate(w, "admin_users.html", adminUsersPageData{
			Users: users,
			Error: "Không thể tạo user. Email có thể đã tồn tại.",
		})
		return
	}

	users, _ := h.authUserService.ListUsers(r.Context())
	_ = h.templates.ExecuteTemplate(w, "admin_users.html", adminUsersPageData{
		Users:   users,
		Success: "Tạo user thành công.",
	})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	http.SetCookie(w, &http.Cookie{
		Name:     "chat_session_id",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/login", http.StatusFound)
}

func (h *Handler) renderChatPage(w http.ResponseWriter, r *http.Request, user auth.CurrentUser, sessionID int64) {
	sessions, err := h.chatService.ListSessions(r.Context(), user.ID)
	if err != nil {
		http.Error(w, "failed to list sessions", http.StatusInternalServerError)
		return
	}

	sessionViews := make([]sessionView, 0, len(sessions))
	for _, session := range sessions {
		sessionViews = append(sessionViews, sessionView{
			ID:       session.ID,
			Title:    session.Title,
			IsActive: session.ID == sessionID,
		})
	}

	messages, err := h.chatService.ListMessages(r.Context(), sessionID)
	if err != nil {
		http.Error(w, "failed to list messages", http.StatusInternalServerError)
		return
	}

	viewMessages := make([]messageView, 0, len(messages))
	for _, message := range messages {
		if message.Role == "tool" {
			continue
		}

		viewMessages = append(viewMessages, messageView{
			Role:        message.Role,
			RoleLabel:   roleLabel(message.Role),
			Content:     message.Content,
			ContentHTML: linkifyArticleLinks(message.Content),
		})
	}

	_ = h.templates.ExecuteTemplate(w, "chat.html", chatPageData{
		CurrentUser: user,
		Sessions:    sessionViews,
		Messages:    viewMessages,
	})
}

func (h *Handler) ChatNew(w http.ResponseWriter, r *http.Request) {
	user, ok := h.currentUser(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	session, err := h.chatService.CreateSession(r.Context(), user.ID, "Đọc báo VnExpress")
	if err != nil {
		http.Error(w, "failed to create chat session", http.StatusInternalServerError)
		return
	}

	h.setCurrentSessionCookie(w, session.ID)
	http.Redirect(w, r, "/chat", http.StatusFound)
}

func (h *Handler) ChatSwitchSession(w http.ResponseWriter, r *http.Request) {
	user, ok := h.currentUser(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	sessionIDText := strings.TrimPrefix(r.URL.Path, "/chat-ui/sessions/")
	sessionID, err := strconv.ParseInt(sessionIDText, 10, 64)
	if err != nil {
		http.Error(w, "invalid session id", http.StatusBadRequest)
		return
	}

	if _, err := h.chatService.GetSession(r.Context(), sessionID, user.ID); err != nil {
		http.Error(w, "chat session not found", http.StatusNotFound)
		return
	}

	h.setCurrentSessionCookie(w, sessionID)
	http.Redirect(w, r, "/chat", http.StatusFound)
}

var articleLinkPattern = regexp.MustCompile(`/read/articles/([0-9]+)`)

func linkifyArticleLinks(content string) template.HTML {
	escaped := template.HTMLEscapeString(content)

	html := articleLinkPattern.ReplaceAllStringFunc(escaped, func(match string) string {
		return `<a href="` + match + `" target="_blank">` + match + `</a>`
	})

	return template.HTML(html)
}

func (h *Handler) ChatDeleteSession(w http.ResponseWriter, r *http.Request) {
	user, ok := h.currentUser(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	sessionID, err := parseDeleteSessionID(r.URL.Path)
	if err != nil {
		http.Error(w, "invalid session id", http.StatusBadRequest)
		return
	}

	if _, err := h.chatService.GetSession(r.Context(), sessionID, user.ID); err != nil {
		http.Error(w, "chat session not found", http.StatusNotFound)
		return
	}

	if err := h.chatService.DeleteSession(r.Context(), sessionID, user.ID); err != nil {
		http.Error(w, "failed to delete session", http.StatusInternalServerError)
		return
	}

	currentSessionID, ok := h.currentSessionID(r)
	if ok && currentSessionID == sessionID {
		sessions, err := h.chatService.ListSessions(r.Context(), user.ID)
		if err != nil {
			http.Error(w, "failed to list sessions", http.StatusInternalServerError)
			return
		}

		if len(sessions) > 0 {
			h.setCurrentSessionCookie(w, sessions[0].ID)
		} else {
			newSession, err := h.chatService.CreateSession(r.Context(), user.ID, "Đọc báo VnExpress")
			if err != nil {
				http.Error(w, "failed to create chat session", http.StatusInternalServerError)
				return
			}

			h.setCurrentSessionCookie(w, newSession.ID)
		}
	}

	http.Redirect(w, r, "/chat", http.StatusFound)
}

func parseDeleteSessionID(path string) (int64, error) {
	trimmed := strings.TrimPrefix(path, "/chat-ui/sessions/")
	trimmed = strings.TrimSuffix(trimmed, "/delete")

	return strconv.ParseInt(trimmed, 10, 64)
}

func titleFromMessage(content string) string {
	content = strings.TrimSpace(content)
	if content == "" {
		return "Đọc báo VnExpress"
	}

	runes := []rune(content)
	if len(runes) > 40 {
		return string(runes[:40]) + "..."
	}

	return content
}

func roleLabel(role string) string {
	switch role {
	case "user":
		return "Bạn"
	case "assistant":
		return "Chatbot"
	default:
		return role
	}
}

func (h *Handler) GetAnalyticPage(w http.ResponseWriter, r *http.Request) {
	user, ok := h.currentUser(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	if user.Role != "ADMIN" {
		http.Error(w, "Forbidden", http.StatusUnauthorized)
		return
	}
	_ = h.templates.ExecuteTemplate(w, "analytics.html", nil)
}

func (h *Handler) GetListUserReadArticles(w http.ResponseWriter, r *http.Request) {
	user, ok := h.currentUser(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	items, err := h.articleService.ListUserReadArticles(r.Context(), user.ID, 50, 0)
	if err != nil {
		http.Error(w, "Failed to get list articles read", http.StatusInternalServerError)
		return
	}
	_ = h.templates.ExecuteTemplate(w, "listRead.html", listReadPageData{
		CurrentUser: user,
		Items:       items,
	})
}
