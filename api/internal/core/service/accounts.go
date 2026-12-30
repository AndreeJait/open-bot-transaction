package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
)

// SessionLife is how long a login lasts.
const SessionLife = 30 * 24 * time.Hour

// DefaultDocLimit is the daily document limit of a new workspace.
const DefaultDocLimit = 50

// Accounts holds the login and admin use cases. Methods marked "admin only"
// trust the caller to have checked that.
type Accounts struct {
	repo     AccountRepository
	contacts ContactRepository
	tx       Transactor
	hasher   PasswordHasher
	env      Env
	dummy    string // a hash to compare with when the login does not exist
}

// NewAccounts returns the account use cases.
func NewAccounts(repo AccountRepository, contacts ContactRepository, tx Transactor, hasher PasswordHasher, env Env) (*Accounts, error) {
	dummy, err := hasher.Hash(rand.Text())
	if err != nil {
		return nil, fmt.Errorf("hash: %w", err)
	}
	return &Accounts{repo: repo, contacts: contacts, tx: tx, hasher: hasher, env: env, dummy: dummy}, nil
}

func tokenHash(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

var errBadLogin = domain.Errorf(domain.ErrUnauthorized, "email/nomor HP atau kata sandi salah")

// Login checks an email or phone number and a password, and returns a new
// session token. The answer does not say which of the two was wrong.
func (s *Accounts) Login(ctx context.Context, login, password string) (string, domain.User, error) {
	login = strings.ToLower(strings.TrimSpace(login))
	if !strings.Contains(login, "@") {
		if p, err := domain.NormalizePhone(login); err == nil {
			login = p
		}
	}
	u, err := s.repo.FindUserByLogin(ctx, login)
	if errors.Is(err, domain.ErrNotFound) {
		s.hasher.Verify(s.dummy, password) // same time as a real check
		return "", domain.User{}, errBadLogin
	}
	if err != nil {
		return "", domain.User{}, err
	}
	if !s.hasher.Verify(u.PasswordHash, password) || !u.Active {
		return "", domain.User{}, errBadLogin
	}
	token := rand.Text() + rand.Text()
	now := s.env.Now()
	if err := s.repo.CreateSession(ctx, tokenHash(token), u.ID, now, now.Add(SessionLife)); err != nil {
		return "", domain.User{}, err
	}
	return token, u, nil
}

// Authenticate returns the active user of a session token.
func (s *Accounts) Authenticate(ctx context.Context, token string) (domain.User, error) {
	if token == "" {
		return domain.User{}, domain.Errorf(domain.ErrUnauthorized, "silakan masuk dulu")
	}
	u, err := s.repo.GetSessionUser(ctx, tokenHash(token), s.env.Now())
	if errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, domain.Errorf(domain.ErrUnauthorized, "sesi berakhir, silakan masuk lagi")
	}
	return u, err
}

// Logout ends a session.
func (s *Accounts) Logout(ctx context.Context, token string) error {
	return s.repo.DeleteSession(ctx, tokenHash(token))
}

func (s *Accounts) hash(password string) (string, error) {
	if n := utf8.RuneCountInString(password); n < domain.MinPassword || len(password) > 200 {
		return "", domain.Errorf(domain.ErrInvalid, "kata sandi minimal %d karakter", domain.MinPassword)
	}
	return s.hasher.Hash(password)
}

// ChangePassword sets the user's own password and ends all their sessions.
func (s *Accounts) ChangePassword(ctx context.Context, userID, current, next string) error {
	u, err := s.repo.GetUser(ctx, userID)
	if err != nil {
		return err
	}
	if !s.hasher.Verify(u.PasswordHash, current) {
		return domain.Errorf(domain.ErrInvalid, "kata sandi sekarang salah")
	}
	return s.SetPassword(ctx, userID, next)
}

// SetLanguage sets the language of the panel and the bot for a user.
func (s *Accounts) SetLanguage(ctx context.Context, userID string, l domain.Lang) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		u, err := s.repo.GetUser(ctx, userID)
		if err != nil {
			return err
		}
		u.Language = l
		if err := u.Normalize(); err != nil {
			return err
		}
		return s.repo.UpdateUser(ctx, u)
	})
}

// SetAlerts says whether the bot may write to a user first.
func (s *Accounts) SetAlerts(ctx context.Context, userID string, on bool) error {
	return s.repo.SetAlertsOff(ctx, userID, !on)
}

// SetPassword sets a password and ends the user's sessions. Admin only.
func (s *Accounts) SetPassword(ctx context.Context, userID, password string) error {
	hash, err := s.hash(password)
	if err != nil {
		return err
	}
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		u, err := s.repo.GetUser(ctx, userID)
		if err != nil {
			return err
		}
		u.PasswordHash = hash
		if err := s.repo.UpdateUser(ctx, u); err != nil {
			return err
		}
		return s.repo.DeleteUserSessions(ctx, userID)
	})
}

// Bootstrap creates the first admin, if there is no active admin yet. It
// reports whether it did.
func (s *Accounts) Bootstrap(ctx context.Context, login, password string) (bool, error) {
	n, err := s.repo.CountActiveAdmins(ctx)
	if err != nil || n > 0 {
		return false, err
	}
	u := domain.User{Name: "Admin", IsAdmin: true}
	if strings.Contains(login, "@") {
		u.Email = login
	} else {
		u.Phone = login
	}
	_, err = s.CreateUser(ctx, NewUser{User: u, Password: password, WorkspaceName: "Pribadi", WorkspaceKind: domain.Personal})
	return err == nil, err
}

// NewUser is the input of Accounts.CreateUser.
type NewUser struct {
	User          domain.User
	Password      string
	WorkspaceName string // "" means no first workspace
	WorkspaceKind domain.WorkspaceKind
}

// CreateUser adds a user, with a first workspace. Admin only.
func (s *Accounts) CreateUser(ctx context.Context, in NewUser) (domain.User, error) {
	u := in.User
	if err := u.Normalize(); err != nil {
		return u, err
	}
	hash, err := s.hash(in.Password)
	if err != nil {
		return u, err
	}
	u.ID, u.PasswordHash, u.Active, u.CreatedAt = s.env.NewID(), hash, true, s.env.Now()
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.repo.CreateUser(ctx, u); err != nil {
			return err
		}
		if in.WorkspaceName == "" {
			return nil
		}
		w := domain.Workspace{Name: in.WorkspaceName, Kind: in.WorkspaceKind, DailyDocLimit: DefaultDocLimit}
		w, err := s.CreateWorkspace(ctx, w)
		if err != nil {
			return err
		}
		return s.repo.AddMember(ctx, w.ID, u.ID, s.env.Now())
	})
	return u, err
}

// UpdateUser changes name, email, phone, admin and active. Turning a user
// off ends their sessions. The last active admin cannot be turned off.
// Admin only.
func (s *Accounts) UpdateUser(ctx context.Context, in domain.User) (domain.User, error) {
	if err := in.Normalize(); err != nil {
		return in, err
	}
	var u domain.User
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		if u, err = s.repo.GetUser(ctx, in.ID); err != nil {
			return err
		}
		u.Name, u.Email, u.Phone, u.IsAdmin, u.Active, u.Language = in.Name, in.Email, in.Phone, in.IsAdmin, in.Active, in.Language
		if err := s.repo.UpdateUser(ctx, u); err != nil {
			return err
		}
		n, err := s.repo.CountActiveAdmins(ctx)
		if err != nil {
			return err
		}
		if n == 0 {
			return domain.Errorf(domain.ErrConflict, "harus ada minimal satu admin aktif")
		}
		if !u.Active {
			return s.repo.DeleteUserSessions(ctx, u.ID)
		}
		return nil
	})
	return u, err
}

// ListUsers returns all users. Admin only.
func (s *Accounts) ListUsers(ctx context.Context) ([]domain.User, error) {
	return s.repo.ListUsers(ctx)
}

// CreateWorkspace adds a workspace without members. Admin only.
func (s *Accounts) CreateWorkspace(ctx context.Context, w domain.Workspace) (domain.Workspace, error) {
	if err := w.Normalize(); err != nil {
		return w, err
	}
	w.ID, w.CreatedAt = s.env.NewID(), s.env.Now()
	return w, s.repo.CreateWorkspace(ctx, w)
}

// UpdateWorkspace changes a workspace. Admin only.
func (s *Accounts) UpdateWorkspace(ctx context.Context, w domain.Workspace) (domain.Workspace, error) {
	if err := w.Normalize(); err != nil {
		return w, err
	}
	return w, s.repo.UpdateWorkspace(ctx, w)
}

// WorkspaceMembers is a workspace and the ids of its members.
type WorkspaceMembers struct {
	domain.Workspace
	Members []string
}

// ListWorkspaces returns all workspaces with members. Admin only: it shows
// who is in a ledger, never what is in it.
func (s *Accounts) ListWorkspaces(ctx context.Context) ([]WorkspaceMembers, error) {
	list, err := s.repo.ListWorkspaces(ctx)
	if err != nil {
		return nil, err
	}
	members, err := s.repo.ListMembers(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]WorkspaceMembers, len(list))
	for i, w := range list {
		out[i] = WorkspaceMembers{w, members[w.ID]}
	}
	return out, nil
}

// AddMember lets a user into a workspace. Admin only.
func (s *Accounts) AddMember(ctx context.Context, workspaceID, userID string) error {
	if _, err := s.repo.GetWorkspace(ctx, workspaceID); err != nil {
		return err
	}
	if _, err := s.repo.GetUser(ctx, userID); err != nil {
		return err
	}
	return s.repo.AddMember(ctx, workspaceID, userID, s.env.Now())
}

// RemoveMember takes a user out of a workspace. Admin only.
func (s *Accounts) RemoveMember(ctx context.Context, workspaceID, userID string) error {
	n, err := s.contacts.CountContactsOf(ctx, workspaceID, userID)
	if err != nil {
		return err
	}
	if n > 0 {
		return domain.Errorf(domain.ErrConflict, "pindahkan dulu kontak bot pengguna ini ke buku lain")
	}
	return s.repo.RemoveMember(ctx, workspaceID, userID)
}

// UserWorkspaces returns the workspaces a user is a member of.
func (s *Accounts) UserWorkspaces(ctx context.Context, userID string) ([]domain.Workspace, error) {
	return s.repo.ListUserWorkspaces(ctx, userID)
}

// Workspace returns a workspace the user is a member of. For anyone else,
// admins included, it does not exist.
func (s *Accounts) Workspace(ctx context.Context, userID, workspaceID string) (domain.Workspace, error) {
	ok, err := s.repo.IsMember(ctx, workspaceID, userID)
	if err != nil {
		return domain.Workspace{}, err
	}
	if !ok {
		return domain.Workspace{}, domain.Errorf(domain.ErrNotFound, "buku tidak ditemukan")
	}
	return s.repo.GetWorkspace(ctx, workspaceID)
}

// SaveContact adds (no ID) or changes a whitelist entry. The channel and
// handle of an existing entry stay as they are. Admin only.
func (s *Accounts) SaveContact(ctx context.Context, c domain.Contact) (domain.Contact, error) {
	c.Label = strings.TrimSpace(c.Label)
	if ok, err := s.repo.IsMember(ctx, c.WorkspaceID, c.UserID); err != nil {
		return c, err
	} else if !ok {
		return c, domain.Errorf(domain.ErrInvalid, "pengguna itu bukan anggota buku yang dipilih")
	}
	if c.ID != "" {
		old, err := s.contacts.GetContact(ctx, c.ID)
		if err != nil {
			return c, err
		}
		if old.WorkspaceID != c.WorkspaceID || old.UserID != c.UserID {
			old.Draft = nil // it was meant for the other ledger
		}
		old.UserID, old.WorkspaceID, old.Label, old.Active = c.UserID, c.WorkspaceID, c.Label, c.Active
		return old, s.contacts.UpdateContact(ctx, old)
	}
	handle, err := domain.NormalizeHandle(c.Channel, c.Handle)
	if err != nil {
		return c, err
	}
	c.ID, c.Handle, c.Active, c.CreatedAt, c.ExternalID = s.env.NewID(), handle, true, s.env.Now(), ""
	if !strings.HasPrefix(handle, "@") {
		c.ExternalID = handle // phone numbers and numeric ids are permanent
	}
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.contacts.CreateContact(ctx, c); err != nil {
			return err
		}
		if c.ExternalID != "" {
			return s.contacts.DeleteUnknownSender(ctx, c.Channel, c.ExternalID)
		}
		return nil
	})
	return c, err
}

// DeleteContact takes an entry off the whitelist. Admin only.
func (s *Accounts) DeleteContact(ctx context.Context, id string) error {
	return s.contacts.DeleteContact(ctx, id)
}

// ListContacts returns the whitelist. Admin only.
func (s *Accounts) ListContacts(ctx context.Context) ([]domain.Contact, error) {
	return s.contacts.ListContacts(ctx)
}

// ListUnknownSenders returns who was turned away lately. Admin only.
func (s *Accounts) ListUnknownSenders(ctx context.Context) ([]domain.UnknownSender, error) {
	return s.contacts.ListUnknownSenders(ctx)
}

// DeleteUnknownSender forgets one of them. Admin only.
func (s *Accounts) DeleteUnknownSender(ctx context.Context, ch domain.Channel, externalID string) error {
	return s.contacts.DeleteUnknownSender(ctx, ch, externalID)
}

// CleanUp deletes expired sessions and old message ids.
func (s *Accounts) CleanUp(ctx context.Context) error { return s.contacts.CleanUp(ctx, s.env.Now()) }
