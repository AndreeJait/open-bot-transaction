// Package service holds the use cases and the interfaces (driven ports) they
// need from the outside world. Outbound adapters implement the ports;
// inbound adapters call the use cases directly.
package service

import (
	"context"
	"time"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
)

// Transactor runs fn in one transaction: repository calls with the ctx given
// to fn are committed together, or rolled back if fn returns an error.
type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// AccountRepository stores users, sessions, workspaces and members. Methods
// that look for one thing return an error wrapping domain.ErrNotFound if it
// is not there, and domain.ErrConflict if a unique value is taken.
type AccountRepository interface {
	CreateUser(ctx context.Context, u domain.User) error
	UpdateUser(ctx context.Context, u domain.User) error
	GetUser(ctx context.Context, id string) (domain.User, error)
	FindUserByLogin(ctx context.Context, login string) (domain.User, error)
	ListUsers(ctx context.Context) ([]domain.User, error)
	SetAlertsOff(ctx context.Context, userID string, off bool) error
	CountActiveAdmins(ctx context.Context) (int64, error)

	CreateSession(ctx context.Context, tokenHash, userID string, created, expires time.Time) error
	GetSessionUser(ctx context.Context, tokenHash string, now time.Time) (domain.User, error)
	DeleteSession(ctx context.Context, tokenHash string) error
	DeleteUserSessions(ctx context.Context, userID string) error

	CreateWorkspace(ctx context.Context, w domain.Workspace) error
	UpdateWorkspace(ctx context.Context, w domain.Workspace) error
	GetWorkspace(ctx context.Context, id string) (domain.Workspace, error)
	// LockWorkspace is GetWorkspace that makes other callers wait until the
	// transaction ends.
	LockWorkspace(ctx context.Context, id string) (domain.Workspace, error)
	ListWorkspaces(ctx context.Context) ([]domain.Workspace, error)
	ListUserWorkspaces(ctx context.Context, userID string) ([]domain.Workspace, error)
	IsMember(ctx context.Context, workspaceID, userID string) (bool, error)
	// ListMembers returns workspace id -> user ids.
	ListMembers(ctx context.Context) (map[string][]string, error)
	AddMember(ctx context.Context, workspaceID, userID string, now time.Time) error
	RemoveMember(ctx context.Context, workspaceID, userID string) error
}

// ContactRepository stores the bot whitelist and who was turned away.
type ContactRepository interface {
	CreateContact(ctx context.Context, c domain.Contact) error
	UpdateContact(ctx context.Context, c domain.Contact) error
	DeleteContact(ctx context.Context, id string) error
	GetContact(ctx context.Context, id string) (domain.Contact, error)
	ListContacts(ctx context.Context) ([]domain.Contact, error)
	FindContactByExternalID(ctx context.Context, ch domain.Channel, externalID string) (domain.Contact, error)
	// FindUnclaimedContact finds an entry with one of the handles that no
	// account has used yet.
	FindUnclaimedContact(ctx context.Context, ch domain.Channel, handles []string) (domain.Contact, error)
	SeenContact(ctx context.Context, id, externalID, chatID string, now time.Time) error
	CountContactsOf(ctx context.Context, workspaceID, userID string) (int64, error)

	SaveUnknownSender(ctx context.Context, s domain.UnknownSender) error
	ListUnknownSenders(ctx context.Context) ([]domain.UnknownSender, error)
	DeleteUnknownSender(ctx context.Context, ch domain.Channel, externalID string) error

	// ClaimMessage reports false if the message was handled before.
	ClaimMessage(ctx context.Context, ch domain.Channel, messageID string, now time.Time) (bool, error)
	// CleanUp deletes expired sessions and old message ids.
	CleanUp(ctx context.Context, now time.Time) error
}

// DocumentRepository stores documents with their items; it is the OCR queue
// too.
type DocumentRepository interface {
	CreateDocument(ctx context.Context, d domain.Document) error
	GetDocument(ctx context.Context, id string) (domain.Document, error)
	LockDocument(ctx context.Context, id string) (domain.Document, error)
	// UpdateDocument saves everything but the upload itself.
	UpdateDocument(ctx context.Context, d domain.Document) error
	// ClaimDocument takes the next document to read and holds it until
	// lease. It returns domain.ErrNotFound if there is none.
	ClaimDocument(ctx context.Context, now, lease time.Time) (domain.Document, error)
	// ListDocuments returns newest first, starting after beforeID.
	ListDocuments(ctx context.Context, workspaceID string, statuses []domain.DocStatus, beforeID string, limit int) ([]domain.Document, error)
	ListWaitingInChat(ctx context.Context, workspaceID string, ch domain.Channel, chatID string) ([]domain.Document, error)
	CountDocumentsSince(ctx context.Context, workspaceID string, t time.Time) (int64, error)
	FindDocumentByHash(ctx context.Context, workspaceID, sha256 string) (domain.Document, error)
	FindReference(ctx context.Context, workspaceID, reference, exceptID string) (domain.Document, error)
}

// TransactionFilter selects ledger entries. Empty fields match everything.
type TransactionFilter struct {
	Period   domain.Period
	Kind     domain.Kind
	Category string
	Search   string
	// AfterDate and AfterID are the last entry of the previous page.
	AfterDate domain.Date
	AfterID   string
	Limit     int
}

// LedgerRepository stores transactions and adds them up.
type LedgerRepository interface {
	CreateTransaction(ctx context.Context, t domain.Transaction) error
	GetTransaction(ctx context.Context, workspaceID, id string) (domain.Transaction, error)
	UpdateTransaction(ctx context.Context, t domain.Transaction) error
	DeleteTransaction(ctx context.Context, workspaceID, id string) error
	LatestTransactionBy(ctx context.Context, workspaceID, userID string, ch domain.Channel, since time.Time) (domain.Transaction, error)
	// ListTransactions returns newest day first.
	ListTransactions(ctx context.Context, workspaceID string, f TransactionFilter) ([]domain.Transaction, error)
	// Report fills everything but the period.
	Report(ctx context.Context, workspaceID string, p domain.Period) (domain.Report, error)
}

// GoalRepository stores savings goals and the money set aside for them.
type GoalRepository interface {
	CreateGoal(ctx context.Context, g domain.Goal) error
	// UpdateGoal saves the name, target, deadline and last alert.
	UpdateGoal(ctx context.Context, g domain.Goal) error
	DeleteGoal(ctx context.Context, workspaceID, id string) error
	GetGoal(ctx context.Context, workspaceID, id string) (domain.Goal, error)
	LockGoal(ctx context.Context, workspaceID, id string) (domain.Goal, error)
	// ListGoals returns reached goals last, else the nearest deadline first.
	ListGoals(ctx context.Context, workspaceID string) ([]domain.Goal, error)
	// ListUnreachedGoals returns those of all workspaces, by workspace.
	ListUnreachedGoals(ctx context.Context) ([]domain.Goal, error)
	SetGoalAlerted(ctx context.Context, id string, d domain.Date) error

	CreateGoalEntry(ctx context.Context, e domain.GoalEntry) error
	GetGoalEntry(ctx context.Context, goalID, id string) (domain.GoalEntry, error)
	DeleteGoalEntry(ctx context.Context, goalID, id string) error
	ListGoalEntries(ctx context.Context, goalID string, limit int) ([]domain.GoalEntry, error)
	LatestGoalEntryBy(ctx context.Context, workspaceID, userID string, ch domain.Channel, since time.Time) (domain.GoalEntry, error)
	LatestGoalBy(ctx context.Context, workspaceID, userID string, ch domain.Channel, since time.Time) (domain.Goal, error)

	// ListReachableContacts returns the contacts of a workspace's members
	// that want alerts and have written to the bot before, by user, the last
	// used first.
	ListReachableContacts(ctx context.Context, workspaceID string) ([]domain.Contact, error)
}

// PasswordHasher turns passwords into hashes that are slow to guess.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(hash, password string) bool
}

// FileStore keeps uploaded images.
type FileStore interface {
	Save(ctx context.Context, path string, data []byte) error
	Load(ctx context.Context, path string) ([]byte, error)
	Delete(ctx context.Context, path string) error
}

// SlipReader reads a slip or receipt image (the OCR service). An error
// wrapping domain.ErrInvalid means the image can never be read; any other
// error is worth a retry.
type SlipReader interface {
	Read(ctx context.Context, image []byte, mime string) (domain.Reading, error)
}

// Question is what the language model gets to answer.
type Question struct {
	Lang      domain.Lang // to answer in
	Text      string
	Today     domain.Date
	Workspace domain.Workspace
	Report    domain.Report // of this month
	Goals     []domain.Goal
	History   []Turn
}

// Turn is one earlier message of the conversation.
type Turn struct {
	FromBot bool
	Text    string
}

// Intent is what the language model thinks a message means.
type Intent string

// Intents.
const (
	IntentRecord Intent = "record"
	IntentReport Intent = "report"
	IntentUndo   Intent = "undo"
	IntentChat   Intent = "chat"
)

// Interpretation is the language model's answer.
type Interpretation struct {
	Intent  Intent
	Entries []Entry
	Period  string // today, yesterday, this_week, last_week, this_month, last_month or this_year
	Reply   string
}

// Interpreter understands free chat (a language model).
type Interpreter interface {
	Interpret(ctx context.Context, q Question) (Interpretation, error)
}

// Button is a tappable answer. Data comes back in [Inbound.Button].
type Button struct{ Label, Data string }

// Message is what the bot says. Hint tells how to answer by text; channels
// that show Buttons leave it out.
type Message struct {
	Title    string // the first line, or ""
	Text     string
	Question string // what the Buttons answer, or "". It also makes sense alone, as a poll
	Hint     string
	Buttons  [][]Button
}

// Body is the whole message without the hint.
func (m Message) Body() string {
	s := m.Title
	if s != "" && m.Text != "" {
		s += "\n"
	}
	s += m.Text
	if m.Question != "" {
		s += "\n\n" + m.Question
	}
	return s
}

// ButtonUnread is the [Inbound.Button] of an answer that did not arrive in
// readable form.
const ButtonUnread = "unread"

// Messenger sends bot messages.
type Messenger interface {
	Send(ctx context.Context, ch domain.Channel, chatID string, m Message) error
}

// Env is what every service needs from its surroundings: the clock and the
// id generator, which tests fix. Ids must sort by the time they were made.
type Env struct {
	Now   func() time.Time
	NewID func() string
}
