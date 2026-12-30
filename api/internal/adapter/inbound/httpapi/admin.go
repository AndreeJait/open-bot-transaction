package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/AndreeJait/go-corekit/httpx"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/service"
)

func (h *Handler) registerAdmin(mux *http.ServeMux) {
	mux.Handle("GET /v1/admin/users", h.admin(h.listUsers))
	mux.Handle("POST /v1/admin/users", h.admin(h.createUser))
	mux.Handle("PUT /v1/admin/users/{id}", h.admin(h.updateUser))
	mux.Handle("POST /v1/admin/users/{id}/password", h.admin(h.setPassword))
	mux.Handle("GET /v1/admin/workspaces", h.admin(h.listWorkspaces))
	mux.Handle("POST /v1/admin/workspaces", h.admin(h.createWorkspace))
	mux.Handle("PUT /v1/admin/workspaces/{id}", h.admin(h.updateWorkspace))
	mux.Handle("PUT /v1/admin/workspaces/{id}/members/{user}", h.admin(h.addMember))
	mux.Handle("DELETE /v1/admin/workspaces/{id}/members/{user}", h.admin(h.removeMember))
	mux.Handle("GET /v1/admin/contacts", h.admin(h.listContacts))
	mux.Handle("POST /v1/admin/contacts", h.admin(h.saveContact))
	mux.Handle("PUT /v1/admin/contacts/{id}", h.admin(h.saveContact))
	mux.Handle("DELETE /v1/admin/contacts/{id}", h.admin(h.deleteContact))
	mux.Handle("GET /v1/admin/unknown-senders", h.admin(h.listUnknown))
	mux.Handle("DELETE /v1/admin/unknown-senders/{channel}/{id}", h.admin(h.deleteUnknown))
	mux.Handle("GET /v1/admin/channels", h.admin(h.listChannels))
	mux.Handle("POST /v1/admin/channels/whatsapp/webhook", h.admin(h.connectWebhook))
}

func (h *Handler) listUsers(w http.ResponseWriter, r *http.Request) error {
	list, err := h.accounts.ListUsers(r.Context())
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"items": convert(list, toUser)})
}

type userRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	IsAdmin  bool   `json:"is_admin"`
	Active   bool   `json:"active"`
	Language string `json:"language"`
}

func (u userRequest) user(id string) domain.User {
	return domain.User{ID: id, Name: u.Name, Email: u.Email, Phone: u.Phone, IsAdmin: u.IsAdmin, Active: u.Active, Language: domain.Lang(u.Language)}
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		userRequest
		Password      string `json:"password"`
		WorkspaceName string `json:"workspace_name"`
		WorkspaceKind string `json:"workspace_kind"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return err
	}
	u, err := h.accounts.CreateUser(r.Context(), service.NewUser{User: req.user(""), Password: req.Password,
		WorkspaceName: req.WorkspaceName, WorkspaceKind: domain.WorkspaceKind(req.WorkspaceKind)})
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, toUser(u))
	return nil
}

func (h *Handler) updateUser(w http.ResponseWriter, r *http.Request) error {
	var req userRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return err
	}
	u, err := h.accounts.UpdateUser(r.Context(), req.user(r.PathValue("id")))
	if err != nil {
		return err
	}
	return ok(w, toUser(u))
}

func (h *Handler) setPassword(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Password string `json:"password"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return err
	}
	if err := h.accounts.SetPassword(r.Context(), r.PathValue("id"), req.Password); err != nil {
		return err
	}
	return none(w)
}

func (h *Handler) listWorkspaces(w http.ResponseWriter, r *http.Request) error {
	list, err := h.accounts.ListWorkspaces(r.Context())
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"items": convert(list, func(m service.WorkspaceMembers) Workspace {
		v := toWorkspace(m.Workspace)
		v.Members = m.Members
		return v
	})})
}

type workspaceRequest struct {
	Name          string `json:"name"`
	Kind          string `json:"kind"`
	Timezone      string `json:"timezone"`
	DailyDocLimit int    `json:"daily_doc_limit"`
	Color         string `json:"color"`
	UserID        string `json:"user_id"` // the first member, when creating
}

func (q workspaceRequest) workspace(id string) domain.Workspace {
	return domain.Workspace{ID: id, Name: q.Name, Kind: domain.WorkspaceKind(q.Kind), Timezone: q.Timezone, DailyDocLimit: q.DailyDocLimit, Color: domain.Color(q.Color)}
}

func (h *Handler) createWorkspace(w http.ResponseWriter, r *http.Request) error {
	var req workspaceRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return err
	}
	ws, err := h.accounts.CreateWorkspace(r.Context(), req.workspace(""))
	if err != nil {
		return err
	}
	if req.UserID != "" {
		if err := h.accounts.AddMember(r.Context(), ws.ID, req.UserID); err != nil {
			return err
		}
	}
	httpx.WriteJSON(w, http.StatusCreated, toWorkspace(ws))
	return nil
}

func (h *Handler) updateWorkspace(w http.ResponseWriter, r *http.Request) error {
	var req workspaceRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return err
	}
	ws, err := h.accounts.UpdateWorkspace(r.Context(), req.workspace(r.PathValue("id")))
	if err != nil {
		return err
	}
	return ok(w, toWorkspace(ws))
}

func (h *Handler) addMember(w http.ResponseWriter, r *http.Request) error {
	if err := h.accounts.AddMember(r.Context(), r.PathValue("id"), r.PathValue("user")); err != nil {
		return err
	}
	return none(w)
}

func (h *Handler) removeMember(w http.ResponseWriter, r *http.Request) error {
	if err := h.accounts.RemoveMember(r.Context(), r.PathValue("id"), r.PathValue("user")); err != nil {
		return err
	}
	return none(w)
}

// Contact is the JSON form of a whitelist entry.
type Contact struct {
	ID          string     `json:"id"`
	Channel     string     `json:"channel"`
	Handle      string     `json:"handle"`
	UserID      string     `json:"user_id"`
	WorkspaceID string     `json:"workspace_id"`
	Label       string     `json:"label"`
	Active      bool       `json:"active"`
	LastSeenAt  *time.Time `json:"last_seen_at"`
}

func toContact(c domain.Contact) Contact {
	return Contact{ID: c.ID, Channel: string(c.Channel), Handle: c.Handle, UserID: c.UserID, WorkspaceID: c.WorkspaceID, Label: c.Label,
		Active: c.Active, LastSeenAt: c.LastSeenAt}
}

func (h *Handler) listContacts(w http.ResponseWriter, r *http.Request) error {
	list, err := h.accounts.ListContacts(r.Context())
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"items": convert(list, toContact)})
}

func (h *Handler) saveContact(w http.ResponseWriter, r *http.Request) error {
	var req Contact
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return err
	}
	c, err := h.accounts.SaveContact(r.Context(), domain.Contact{ID: r.PathValue("id"), Channel: domain.Channel(req.Channel), Handle: req.Handle,
		UserID: req.UserID, WorkspaceID: req.WorkspaceID, Label: req.Label, Active: req.Active})
	if err != nil {
		return err
	}
	return ok(w, toContact(c))
}

func (h *Handler) deleteContact(w http.ResponseWriter, r *http.Request) error {
	if err := h.accounts.DeleteContact(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	return none(w)
}

type unknownJSON struct {
	Channel    string    `json:"channel"`
	ExternalID string    `json:"external_id"`
	Handle     string    `json:"handle"`
	Name       string    `json:"name"`
	Messages   int       `json:"messages"`
	LastSeenAt time.Time `json:"last_seen_at"`
}

func (h *Handler) listUnknown(w http.ResponseWriter, r *http.Request) error {
	list, err := h.accounts.ListUnknownSenders(r.Context())
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"items": convert(list, func(u domain.UnknownSender) unknownJSON {
		return unknownJSON{string(u.Channel), u.ExternalID, u.Handle, u.Name, u.MessageCount, u.LastSeenAt}
	})})
}

func (h *Handler) deleteUnknown(w http.ResponseWriter, r *http.Request) error {
	if err := h.accounts.DeleteUnknownSender(r.Context(), domain.Channel(r.PathValue("channel")), r.PathValue("id")); err != nil {
		return err
	}
	return none(w)
}

type channelJSON struct {
	Name       string `json:"name"`
	Configured bool   `json:"configured"`
	Connected  bool   `json:"connected"`
	Detail     string `json:"detail"`
	// For WhatsApp: this API, if the session sends messages here, and what
	// that address should be.
	Webhook     string `json:"webhook,omitempty"`
	WantWebhook string `json:"want_webhook,omitempty"`
}

func (h *Handler) listChannels(w http.ResponseWriter, r *http.Request) error {
	lang := language(r)
	reason := func(err error) string {
		if e, ok := errors.AsType[*domain.Error](err); ok {
			s := e.In(lang)
			return strings.ToUpper(s[:1]) + s[1:]
		}
		return err.Error()
	}
	status := func(name string, fn func() error) channelJSON {
		c := channelJSON{Name: name, Configured: fn != nil}
		if fn != nil {
			if err := fn(); err != nil {
				c.Detail = err.Error()
			} else {
				c.Connected = true
			}
		}
		return c
	}
	wa := channelJSON{Name: "whatsapp", Configured: h.channels.WhatsApp != nil}
	if g := h.channels.WhatsApp; g != nil {
		if err := g.State(r.Context()); err != nil {
			wa.Detail = reason(err)
		} else {
			wa.Connected = true
			wa.Webhook, _ = g.Webhook(r.Context())
		}
		wa.WantWebhook = g.WantWebhook()
	}
	ocr := status("ocr", func() error { return h.channels.OCR(r.Context()) })
	llm := channelJSON{Name: "llm", Configured: h.channels.LLM, Connected: h.channels.LLM}
	return ok(w, map[string]any{"items": []channelJSON{wa, status("telegram", h.channels.Telegram), status("discord", h.channels.Discord), ocr, llm}})
}

func (h *Handler) connectWebhook(w http.ResponseWriter, r *http.Request) error {
	if h.channels.WhatsApp == nil {
		return domain.Errorf(domain.ErrConflict, "WhatsApp belum dikonfigurasi di server")
	}
	if err := h.channels.WhatsApp.ConnectWebhook(r.Context()); err != nil {
		return err
	}
	return none(w)
}
