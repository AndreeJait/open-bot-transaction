// Package httpapi is the JSON/HTTP inbound adapter for the web panel.
// Handlers decode the request, call the service and encode the result; they
// hold no business rules.
package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/AndreeJait/go-corekit/httpx"
	"github.com/AndreeJait/go-corekit/ratelimit"

	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/inbound/apierr"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/service"
)

// Cookie is the name of the session cookie.
const Cookie = "slipledger_session"

// WhatsApp is what the admin panel can do with the WhatsApp gateway.
type WhatsApp interface {
	// State is nil if WhatsApp is connected.
	State(ctx context.Context) error
	Webhook(ctx context.Context) (string, error)
	WantWebhook() string
	ConnectWebhook(ctx context.Context) error
}

// Channels says which bots are configured. Nil fields are off.
type Channels struct {
	WhatsApp WhatsApp
	Telegram func() error
	Discord  func() error
	OCR      func(ctx context.Context) error
	LLM      bool
}

// Handler serves the API of the web panel.
type Handler struct {
	accounts *service.Accounts
	ledger   *service.Ledger
	docs     *service.Documents
	goals    *service.Goals
	channels Channels
	logins   ratelimit.Limiter
	secure   bool
	now      func() time.Time
}

// Config is what New needs besides the services.
type Config struct {
	Channels Channels
	// Logins limits login attempts per account name.
	Logins ratelimit.Limiter
	// SecureCookie is true when the panel is on HTTPS.
	SecureCookie bool
}

// New returns the API handler.
func New(accounts *service.Accounts, ledger *service.Ledger, docs *service.Documents, goals *service.Goals, cfg Config) *Handler {
	return &Handler{accounts: accounts, ledger: ledger, docs: docs, goals: goals, channels: cfg.Channels, logins: cfg.Logins, secure: cfg.SecureCookie, now: time.Now}
}

type userKey struct{}

func caller(r *http.Request) domain.User {
	u, _ := r.Context().Value(userKey{}).(domain.User)
	return u
}

// LanguageHeader carries the language the panel shows.
const LanguageHeader = "X-Language"

func language(r *http.Request) domain.Lang { return domain.ParseLang(r.Header.Get(LanguageHeader)) }

// handle maps domain errors to status codes.
func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(func(w http.ResponseWriter, r *http.Request) error { return apierr.From(fn(w, r), language(r)) })
}

// user lets only logged-in people through.
func (h *Handler) user(fn httpx.HandlerFunc) http.Handler {
	return handle(func(w http.ResponseWriter, r *http.Request) error {
		token := ""
		if c, err := r.Cookie(Cookie); err == nil {
			token = c.Value
		}
		u, err := h.accounts.Authenticate(r.Context(), token)
		if err != nil {
			return err
		}
		w.Header().Set("Cache-Control", "no-store")
		return fn(w, r.WithContext(context.WithValue(r.Context(), userKey{}, u)))
	})
}

// admin lets only admins through.
func (h *Handler) admin(fn httpx.HandlerFunc) http.Handler {
	return h.user(func(w http.ResponseWriter, r *http.Request) error {
		if !caller(r).IsAdmin {
			return domain.Errorf(domain.ErrForbidden, "khusus admin")
		}
		return fn(w, r)
	})
}

// workspace lets only members of {ws} through.
func (h *Handler) workspace(fn func(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error) http.Handler {
	return h.user(func(w http.ResponseWriter, r *http.Request) error {
		ws, err := h.accounts.Workspace(r.Context(), caller(r).ID, r.PathValue("ws"))
		if err != nil {
			return err
		}
		return fn(w, r, ws)
	})
}

// Register adds the routes to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.Handle("POST /v1/auth/login", handle(h.login))
	mux.Handle("POST /v1/auth/logout", h.user(h.logout))
	mux.Handle("GET /v1/me", h.user(h.me))
	mux.Handle("POST /v1/me/password", h.user(h.changePassword))
	mux.Handle("PUT /v1/me/language", h.user(h.setLanguage))
	mux.Handle("PUT /v1/me/alerts", h.user(h.setAlerts))

	mux.Handle("GET /v1/workspaces/{ws}/report", h.workspace(h.report))
	mux.Handle("GET /v1/workspaces/{ws}/transactions", h.workspace(h.listTransactions))
	mux.Handle("GET /v1/workspaces/{ws}/transactions.csv", h.workspace(h.exportTransactions))
	mux.Handle("POST /v1/workspaces/{ws}/transactions", h.workspace(h.createTransaction))
	mux.Handle("PUT /v1/workspaces/{ws}/transactions/{id}", h.workspace(h.updateTransaction))
	mux.Handle("DELETE /v1/workspaces/{ws}/transactions/{id}", h.workspace(h.deleteTransaction))

	mux.Handle("GET /v1/workspaces/{ws}/documents", h.workspace(h.listDocuments))
	mux.Handle("POST /v1/workspaces/{ws}/documents", h.workspace(h.uploadDocument))
	mux.Handle("GET /v1/workspaces/{ws}/documents/{id}", h.workspace(h.getDocument))
	mux.Handle("GET /v1/workspaces/{ws}/documents/{id}/image", h.workspace(h.documentImage))
	mux.Handle("POST /v1/workspaces/{ws}/documents/{id}/record", h.workspace(h.recordDocument))
	mux.Handle("POST /v1/workspaces/{ws}/documents/{id}/discard", h.workspace(h.discardDocument))
	mux.Handle("POST /v1/workspaces/{ws}/documents/{id}/retry", h.workspace(h.retryDocument))

	mux.Handle("GET /v1/workspaces/{ws}/goals", h.workspace(h.listGoals))
	mux.Handle("POST /v1/workspaces/{ws}/goals", h.workspace(h.createGoal))
	mux.Handle("PUT /v1/workspaces/{ws}/goals/{id}", h.workspace(h.updateGoal))
	mux.Handle("DELETE /v1/workspaces/{ws}/goals/{id}", h.workspace(h.deleteGoal))
	mux.Handle("GET /v1/workspaces/{ws}/goals/{id}/entries", h.workspace(h.listGoalEntries))
	mux.Handle("POST /v1/workspaces/{ws}/goals/{id}/entries", h.workspace(h.createGoalEntry))
	mux.Handle("DELETE /v1/workspaces/{ws}/goals/{id}/entries/{entry}", h.workspace(h.deleteGoalEntry))

	h.registerAdmin(mux)
}

func ok(w http.ResponseWriter, v any) error { httpx.WriteJSON(w, http.StatusOK, v); return nil }

func none(w http.ResponseWriter) error { w.WriteHeader(http.StatusNoContent); return nil }

// User is the JSON form of a user.
type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	IsAdmin   bool      `json:"is_admin"`
	Active    bool      `json:"active"`
	Language  string    `json:"language"`
	Alerts    bool      `json:"alerts"`
	CreatedAt time.Time `json:"created_at"`
}

func toUser(u domain.User) User {
	return User{ID: u.ID, Name: u.Name, Email: u.Email, Phone: u.Phone, IsAdmin: u.IsAdmin, Active: u.Active, Language: string(u.Language), Alerts: !u.AlertsOff, CreatedAt: u.CreatedAt}
}

// Workspace is the JSON form of a workspace.
type Workspace struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Kind          string   `json:"kind"`
	Timezone      string   `json:"timezone"`
	DailyDocLimit int      `json:"daily_doc_limit"`
	Color         string   `json:"color"`
	Today         string   `json:"today,omitempty"`
	Members       []string `json:"members,omitempty"`
}

func toWorkspace(w domain.Workspace) Workspace {
	return Workspace{ID: w.ID, Name: w.Name, Kind: string(w.Kind), Timezone: w.Timezone, DailyDocLimit: w.DailyDocLimit, Color: string(w.Color)}
}

func convert[A, B any](list []A, fn func(A) B) []B {
	out := make([]B, len(list))
	for i, a := range list {
		out[i] = fn(a)
	}
	return out
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return err
	}
	if len(req.Login) > 200 || len(req.Password) > 200 {
		return domain.Errorf(domain.ErrInvalid, "isian terlalu panjang")
	}
	res, err := h.logins.Allow(r.Context(), strings.ToLower(strings.TrimSpace(req.Login)))
	if err != nil {
		return err
	}
	if !res.Allowed {
		return domain.Errorf(domain.ErrLimited, "terlalu banyak percobaan masuk, coba lagi beberapa menit lagi")
	}
	token, u, err := h.accounts.Login(r.Context(), req.Login, req.Password)
	if err != nil {
		return err
	}
	h.setCookie(w, token, int(service.SessionLife.Seconds()))
	return ok(w, toUser(u))
}

func (h *Handler) setCookie(w http.ResponseWriter, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: Cookie, Value: token, Path: "/", MaxAge: maxAge, HttpOnly: true, Secure: h.secure, SameSite: http.SameSiteLaxMode})
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) error {
	if c, err := r.Cookie(Cookie); err == nil {
		if err := h.accounts.Logout(r.Context(), c.Value); err != nil {
			return err
		}
	}
	h.setCookie(w, "", -1)
	return none(w)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) error {
	list, err := h.accounts.UserWorkspaces(r.Context(), caller(r).ID)
	if err != nil {
		return err
	}
	return ok(w, map[string]any{
		"user": toUser(caller(r)),
		"workspaces": convert(list, func(d domain.Workspace) Workspace {
			v := toWorkspace(d)
			v.Today = string(d.Today(h.now()))
			return v
		}),
		"categories": map[string][]string{"income": domain.IncomeCategories, "expense": domain.ExpenseCategories},
	})
}

func (h *Handler) setLanguage(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Language string `json:"language"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return err
	}
	if err := h.accounts.SetLanguage(r.Context(), caller(r).ID, domain.Lang(req.Language)); err != nil {
		return err
	}
	return none(w)
}

func (h *Handler) setAlerts(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Alerts bool `json:"alerts"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return err
	}
	if err := h.accounts.SetAlerts(r.Context(), caller(r).ID, req.Alerts); err != nil {
		return err
	}
	return none(w)
}

func (h *Handler) changePassword(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Current string `json:"current"`
		Next    string `json:"next"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return err
	}
	if err := h.accounts.ChangePassword(r.Context(), caller(r).ID, req.Current, req.Next); err != nil {
		return err
	}
	h.setCookie(w, "", -1)
	return none(w)
}
