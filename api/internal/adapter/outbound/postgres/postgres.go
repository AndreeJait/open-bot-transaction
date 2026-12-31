// Package postgres implements the repositories on PostgreSQL with
// sqlc-generated queries (see db/queries and sqlc.yaml).
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	pg "github.com/AndreeJait/go-corekit/sql/postgres"

	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/outbound/postgres/sqlcgen"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/service"
)

var (
	_ service.AccountRepository  = (*Store)(nil)
	_ service.ContactRepository  = (*Store)(nil)
	_ service.DocumentRepository = (*Store)(nil)
	_ service.LedgerRepository   = (*Store)(nil)
)

// Store implements all repositories. Calls join the transaction in ctx, if
// the TxManager started one.
type Store struct{ txm *pg.TxManager }

// New returns a Store that runs queries through txm.
func New(txm *pg.TxManager) *Store { return &Store{txm: txm} }

func (s *Store) q(ctx context.Context) *sqlcgen.Queries { return sqlcgen.New(s.txm.DB(ctx)) }

// taken says in Indonesian which unique value is in use, by constraint.
var taken = map[string]string{
	"users_email_key":                  "email sudah dipakai",
	"users_phone_key":                  "nomor HP sudah dipakai",
	"contacts_channel_handle_key":      "kontak itu sudah ada di daftar",
	"contacts_channel_external_id_key": "kontak itu sudah ada di daftar",
	"transactions_document_id_key":     "dokumen sudah dicatat",
	"goals_name":                       "target dengan nama itu sudah ada",
}

// check turns database errors into domain errors. what names the thing.
func check(err error, what string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Errorf(domain.ErrNotFound, "%s tidak ditemukan", what)
	}
	if e, ok := errors.AsType[*pgconn.PgError](err); ok && e.Code == "23505" {
		msg := taken[e.ConstraintName]
		if msg == "" {
			return domain.Errorf(domain.ErrConflict, "%s sudah ada", what)
		}
		return domain.Errorf(domain.ErrConflict, msg)
	}
	return fmt.Errorf("%s: %w", what, err)
}

// one checks an update or delete that must touch a row.
func one(n int64, err error, what string) error {
	if err == nil && n == 0 {
		err = pgx.ErrNoRows
	}
	return check(err, what)
}

func null(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func convert[A, B any](list []A, fn func(A) B) []B {
	out := make([]B, len(list))
	for i, a := range list {
		out[i] = fn(a)
	}
	return out
}

func limit(n int) int32 { return int32(min(max(n, 0), math.MaxInt32)) } //nolint:gosec // clamped

// Users and sessions.

func toUser(u sqlcgen.User) domain.User {
	return domain.User{ID: u.ID, Name: u.Name, Email: str(u.Email), Phone: str(u.Phone), PasswordHash: u.PasswordHash,
		IsAdmin: u.IsAdmin, Active: u.Active, Language: domain.Lang(u.Language), AlertsOff: u.AlertsOff, CreatedAt: u.CreatedAt}
}

// CreateUser implements service.AccountRepository.
func (s *Store) CreateUser(ctx context.Context, u domain.User) error {
	return check(s.q(ctx).CreateUser(ctx, sqlcgen.CreateUserParams{ID: u.ID, Name: u.Name, Email: null(u.Email), Phone: null(u.Phone),
		PasswordHash: u.PasswordHash, IsAdmin: u.IsAdmin, Active: u.Active, CreatedAt: u.CreatedAt, Language: string(u.Language)}), "pengguna")
}

// UpdateUser implements service.AccountRepository.
func (s *Store) UpdateUser(ctx context.Context, u domain.User) error {
	n, err := s.q(ctx).UpdateUser(ctx, sqlcgen.UpdateUserParams{ID: u.ID, Name: u.Name, Email: null(u.Email), Phone: null(u.Phone),
		PasswordHash: u.PasswordHash, IsAdmin: u.IsAdmin, Active: u.Active, Language: string(u.Language)})
	return one(n, err, "pengguna")
}

// GetUser implements service.AccountRepository.
func (s *Store) GetUser(ctx context.Context, id string) (domain.User, error) {
	u, err := s.q(ctx).GetUser(ctx, id)
	return toUser(u), check(err, "pengguna")
}

// FindUserByLogin implements service.AccountRepository.
func (s *Store) FindUserByLogin(ctx context.Context, login string) (domain.User, error) {
	u, err := s.q(ctx).FindUserByLogin(ctx, login)
	return toUser(u), check(err, "pengguna")
}

// ListUsers implements service.AccountRepository.
func (s *Store) ListUsers(ctx context.Context) ([]domain.User, error) {
	l, err := s.q(ctx).ListUsers(ctx)
	return convert(l, toUser), check(err, "pengguna")
}

// SetAlertsOff implements service.AccountRepository.
func (s *Store) SetAlertsOff(ctx context.Context, userID string, off bool) error {
	n, err := s.q(ctx).SetAlertsOff(ctx, sqlcgen.SetAlertsOffParams{ID: userID, AlertsOff: off})
	return one(n, err, "pengguna")
}

// CountActiveAdmins implements service.AccountRepository.
func (s *Store) CountActiveAdmins(ctx context.Context) (int64, error) {
	n, err := s.q(ctx).CountActiveAdmins(ctx)
	return n, check(err, "admin")
}

// CreateSession implements service.AccountRepository.
func (s *Store) CreateSession(ctx context.Context, hash, userID string, created, expires time.Time) error {
	return check(s.q(ctx).CreateSession(ctx, sqlcgen.CreateSessionParams{TokenHash: hash, UserID: userID, ExpiresAt: expires, CreatedAt: created}), "sesi")
}

// GetSessionUser implements service.AccountRepository.
func (s *Store) GetSessionUser(ctx context.Context, hash string, now time.Time) (domain.User, error) {
	u, err := s.q(ctx).GetSessionUser(ctx, sqlcgen.GetSessionUserParams{TokenHash: hash, Now: now})
	return toUser(u), check(err, "sesi")
}

// DeleteSession implements service.AccountRepository.
func (s *Store) DeleteSession(ctx context.Context, hash string) error {
	return check(s.q(ctx).DeleteSession(ctx, hash), "sesi")
}

// DeleteUserSessions implements service.AccountRepository.
func (s *Store) DeleteUserSessions(ctx context.Context, userID string) error {
	return check(s.q(ctx).DeleteUserSessions(ctx, userID), "sesi")
}

// Workspaces.

func toWorkspace(w sqlcgen.Workspace) domain.Workspace {
	return domain.Workspace{ID: w.ID, Name: w.Name, Kind: domain.WorkspaceKind(w.Kind), Timezone: w.Timezone,
		DailyDocLimit: int(w.DailyDocLimit), Color: domain.Color(w.Color), CreatedAt: w.CreatedAt}
}

// CreateWorkspace implements service.AccountRepository.
func (s *Store) CreateWorkspace(ctx context.Context, w domain.Workspace) error {
	return check(s.q(ctx).CreateWorkspace(ctx, sqlcgen.CreateWorkspaceParams{ID: w.ID, Name: w.Name, Kind: string(w.Kind),
		Timezone: w.Timezone, DailyDocLimit: limit(w.DailyDocLimit), CreatedAt: w.CreatedAt, Color: string(w.Color)}), "buku")
}

// UpdateWorkspace implements service.AccountRepository.
func (s *Store) UpdateWorkspace(ctx context.Context, w domain.Workspace) error {
	n, err := s.q(ctx).UpdateWorkspace(ctx, sqlcgen.UpdateWorkspaceParams{ID: w.ID, Name: w.Name, Kind: string(w.Kind),
		Timezone: w.Timezone, DailyDocLimit: limit(w.DailyDocLimit), Color: string(w.Color)})
	return one(n, err, "buku")
}

// GetWorkspace implements service.AccountRepository.
func (s *Store) GetWorkspace(ctx context.Context, id string) (domain.Workspace, error) {
	w, err := s.q(ctx).GetWorkspace(ctx, id)
	return toWorkspace(w), check(err, "buku")
}

// LockWorkspace implements service.AccountRepository.
func (s *Store) LockWorkspace(ctx context.Context, id string) (domain.Workspace, error) {
	w, err := s.q(ctx).LockWorkspace(ctx, id)
	return toWorkspace(w), check(err, "buku")
}

// ListWorkspaces implements service.AccountRepository.
func (s *Store) ListWorkspaces(ctx context.Context) ([]domain.Workspace, error) {
	l, err := s.q(ctx).ListWorkspaces(ctx)
	return convert(l, toWorkspace), check(err, "buku")
}

// ListUserWorkspaces implements service.AccountRepository.
func (s *Store) ListUserWorkspaces(ctx context.Context, userID string) ([]domain.Workspace, error) {
	l, err := s.q(ctx).ListUserWorkspaces(ctx, userID)
	return convert(l, toWorkspace), check(err, "buku")
}

// IsMember implements service.AccountRepository.
func (s *Store) IsMember(ctx context.Context, workspaceID, userID string) (bool, error) {
	ok, err := s.q(ctx).IsMember(ctx, sqlcgen.IsMemberParams{WorkspaceID: workspaceID, UserID: userID})
	return ok, check(err, "anggota")
}

// ListMembers implements service.AccountRepository.
func (s *Store) ListMembers(ctx context.Context) (map[string][]string, error) {
	l, err := s.q(ctx).ListMembers(ctx)
	out := map[string][]string{}
	for _, m := range l {
		out[m.WorkspaceID] = append(out[m.WorkspaceID], m.UserID)
	}
	return out, check(err, "anggota")
}

// AddMember implements service.AccountRepository.
func (s *Store) AddMember(ctx context.Context, workspaceID, userID string, now time.Time) error {
	return check(s.q(ctx).AddMember(ctx, sqlcgen.AddMemberParams{WorkspaceID: workspaceID, UserID: userID, CreatedAt: now}), "anggota")
}

// RemoveMember implements service.AccountRepository.
func (s *Store) RemoveMember(ctx context.Context, workspaceID, userID string) error {
	return check(s.q(ctx).RemoveMember(ctx, sqlcgen.RemoveMemberParams{WorkspaceID: workspaceID, UserID: userID}), "anggota")
}

// Contacts.

func toContact(c sqlcgen.Contact) domain.Contact {
	out := domain.Contact{ID: c.ID, Channel: domain.Channel(c.Channel), Handle: c.Handle, ExternalID: str(c.ExternalID), ChatID: c.ChatID, UserID: c.UserID,
		WorkspaceID: c.WorkspaceID, Label: c.Label, Active: c.Active, LastSeenAt: c.LastSeenAt, CreatedAt: c.CreatedAt}
	if len(c.Draft) > 0 {
		var d domain.Draft
		if json.Unmarshal(c.Draft, &d) == nil {
			out.Draft = &d
		}
	}
	return out
}

// CreateContact implements service.ContactRepository.
func (s *Store) CreateContact(ctx context.Context, c domain.Contact) error {
	return check(s.q(ctx).CreateContact(ctx, sqlcgen.CreateContactParams{ID: c.ID, Channel: string(c.Channel), Handle: c.Handle,
		ExternalID: null(c.ExternalID), UserID: c.UserID, WorkspaceID: c.WorkspaceID, Label: c.Label, Active: c.Active, CreatedAt: c.CreatedAt}), "kontak")
}

// UpdateContact implements service.ContactRepository.
func (s *Store) UpdateContact(ctx context.Context, c domain.Contact) error {
	var draft []byte
	if c.Draft != nil {
		draft, _ = json.Marshal(c.Draft)
	}
	n, err := s.q(ctx).UpdateContact(ctx, sqlcgen.UpdateContactParams{ID: c.ID, UserID: c.UserID, WorkspaceID: c.WorkspaceID,
		Label: c.Label, Active: c.Active, Draft: draft})
	return one(n, err, "kontak")
}

// DeleteContact implements service.ContactRepository.
func (s *Store) DeleteContact(ctx context.Context, id string) error {
	n, err := s.q(ctx).DeleteContact(ctx, id)
	return one(n, err, "kontak")
}

// GetContact implements service.ContactRepository.
func (s *Store) GetContact(ctx context.Context, id string) (domain.Contact, error) {
	c, err := s.q(ctx).GetContact(ctx, id)
	return toContact(c), check(err, "kontak")
}

// ListContacts implements service.ContactRepository.
func (s *Store) ListContacts(ctx context.Context) ([]domain.Contact, error) {
	l, err := s.q(ctx).ListContacts(ctx)
	return convert(l, toContact), check(err, "kontak")
}

// FindContactByExternalID implements service.ContactRepository.
func (s *Store) FindContactByExternalID(ctx context.Context, ch domain.Channel, externalID string) (domain.Contact, error) {
	c, err := s.q(ctx).FindContactByExternalID(ctx, sqlcgen.FindContactByExternalIDParams{Channel: string(ch), ExternalID: externalID})
	return toContact(c), check(err, "kontak")
}

// FindUnclaimedContact implements service.ContactRepository.
func (s *Store) FindUnclaimedContact(ctx context.Context, ch domain.Channel, handles []string) (domain.Contact, error) {
	c, err := s.q(ctx).FindUnclaimedContact(ctx, sqlcgen.FindUnclaimedContactParams{Channel: string(ch), Handles: handles})
	return toContact(c), check(err, "kontak")
}

// SeenContact implements service.ContactRepository.
func (s *Store) SeenContact(ctx context.Context, id, externalID, chatID string, now time.Time) error {
	return check(s.q(ctx).SeenContact(ctx, sqlcgen.SeenContactParams{ID: id, ExternalID: &externalID, LastSeenAt: &now, ChatID: chatID}), "kontak")
}

// CountContactsOf implements service.ContactRepository.
func (s *Store) CountContactsOf(ctx context.Context, workspaceID, userID string) (int64, error) {
	n, err := s.q(ctx).CountContactsOf(ctx, sqlcgen.CountContactsOfParams{WorkspaceID: workspaceID, UserID: userID})
	return n, check(err, "kontak")
}

// SaveUnknownSender implements service.ContactRepository.
func (s *Store) SaveUnknownSender(ctx context.Context, u domain.UnknownSender) error {
	clean := func(v string) string {
		v = strings.ToValidUTF8(strings.ReplaceAll(v, "\x00", ""), "")
		return string([]rune(v)[:min(100, len([]rune(v)))])
	}
	return check(s.q(ctx).UpsertUnknownSender(ctx, sqlcgen.UpsertUnknownSenderParams{Channel: string(u.Channel), ExternalID: clean(u.ExternalID),
		Handle: clean(u.Handle), Name: clean(u.Name), LastSeenAt: u.LastSeenAt}), "pengirim")
}

// ListUnknownSenders implements service.ContactRepository.
func (s *Store) ListUnknownSenders(ctx context.Context) ([]domain.UnknownSender, error) {
	l, err := s.q(ctx).ListUnknownSenders(ctx)
	return convert(l, func(u sqlcgen.UnknownSender) domain.UnknownSender {
		return domain.UnknownSender{Channel: domain.Channel(u.Channel), ExternalID: u.ExternalID, Handle: u.Handle, Name: u.Name,
			MessageCount: int(u.MessageCount), LastSeenAt: u.LastSeenAt}
	}), check(err, "pengirim")
}

// DeleteUnknownSender implements service.ContactRepository.
func (s *Store) DeleteUnknownSender(ctx context.Context, ch domain.Channel, externalID string) error {
	return check(s.q(ctx).DeleteUnknownSender(ctx, sqlcgen.DeleteUnknownSenderParams{Channel: string(ch), ExternalID: externalID}), "pengirim")
}

// ClaimMessage implements service.ContactRepository.
func (s *Store) ClaimMessage(ctx context.Context, ch domain.Channel, id string, now time.Time) (bool, error) {
	n, err := s.q(ctx).ClaimMessage(ctx, sqlcgen.ClaimMessageParams{Channel: string(ch), MessageID: id, ReceivedAt: now})
	return n == 1, check(err, "pesan")
}

// SavePoll implements waha.Polls.
func (s *Store) SavePoll(ctx context.Context, id string, options map[string]string, now time.Time) error {
	raw, err := json.Marshal(options)
	if err != nil {
		return err
	}
	return check(s.q(ctx).SavePoll(ctx, sqlcgen.SavePollParams{ID: id, Options: raw, CreatedAt: now}), "polling")
}

// Poll implements waha.Polls.
func (s *Store) Poll(ctx context.Context, id string) (map[string]string, error) {
	raw, err := s.q(ctx).GetPoll(ctx, id)
	if err != nil {
		return nil, check(err, "polling")
	}
	var options map[string]string
	return options, json.Unmarshal(raw, &options)
}

// CleanUp implements service.ContactRepository.
func (s *Store) CleanUp(ctx context.Context, now time.Time) error {
	return errors.Join(
		check(s.q(ctx).DeleteExpiredSessions(ctx, now), "sesi"),
		check(s.q(ctx).DeleteOldMessages(ctx, now.AddDate(0, 0, -14)), "pesan"),
		check(s.q(ctx).DeleteOldPolls(ctx, now.AddDate(0, 0, -90)), "polling"),
	)
}
