package domain

import (
	"net/mail"
	"regexp"
	"strings"
	"time"
)

// User can log in to the web panel. Only admins create users.
type User struct {
	ID           string
	Name         string
	Email        string // lower case, or ""
	Phone        string // digits with country code, or ""
	PasswordHash string
	IsAdmin      bool
	Active       bool
	Language     Lang
	AlertsOff    bool // the bot does not write first
	CreatedAt    time.Time
}

// MinPassword is the shortest password accepted.
const MinPassword = 10

// Normalize cleans the fields of u and checks them.
func (u *User) Normalize() error {
	if u.Language == "" {
		u.Language = Indonesian
	}
	if u.Language != Indonesian && u.Language != English {
		return Errorf(ErrInvalid, "bahasa tidak dikenal")
	}
	u.Name = strings.TrimSpace(u.Name)
	if u.Name == "" || len(u.Name) > 100 {
		return Errorf(ErrInvalid, "nama wajib diisi, maksimal 100 karakter")
	}
	u.Email = strings.ToLower(strings.TrimSpace(u.Email))
	if u.Email != "" {
		if a, err := mail.ParseAddress(u.Email); err != nil || a.Address != u.Email {
			return Errorf(ErrInvalid, "alamat email tidak valid")
		}
	}
	if strings.TrimSpace(u.Phone) != "" {
		p, err := NormalizePhone(u.Phone)
		if err != nil {
			return err
		}
		u.Phone = p
	} else {
		u.Phone = ""
	}
	if u.Email == "" && u.Phone == "" {
		return Errorf(ErrInvalid, "isi email atau nomor HP")
	}
	return nil
}

var phoneShape = regexp.MustCompile(`^[1-9][0-9]{7,14}$`)

// NormalizePhone turns "0812-3456-7890" or "+62 812..." into "62812...".
// Numbers without a country code are Indonesian.
func NormalizePhone(s string) (string, error) {
	d := strings.NewReplacer(" ", "", "-", "", ".", "", "(", "", ")", "").Replace(strings.TrimSpace(s))
	switch {
	case strings.HasPrefix(d, "+"):
		d = d[1:]
	case strings.HasPrefix(d, "00"):
		d = d[2:]
	case strings.HasPrefix(d, "0"):
		d = "62" + d[1:]
	case strings.HasPrefix(d, "8"):
		d = "62" + d
	}
	if !phoneShape.MatchString(d) {
		return "", Errorf(ErrInvalid, "nomor HP tidak valid")
	}
	return d, nil
}

// WorkspaceKind says whose money a workspace holds.
type WorkspaceKind string

// Workspace kinds.
const (
	Personal WorkspaceKind = "personal"
	Merchant WorkspaceKind = "merchant"
)

// Workspace is one ledger: a person's own money, or a shop's.
type Workspace struct {
	ID            string
	Name          string
	Kind          WorkspaceKind
	Timezone      string
	DailyDocLimit int
	Color         Color
	CreatedAt     time.Time
}

// Color is the rupiah banknote a workspace is colored after. Green and red
// are left out: they mean income and expense.
type Color string

// Colors, with the note each comes from.
const (
	Biru    Color = "biru"    // Rp50.000
	Ungu    Color = "ungu"    // Rp10.000
	Cokelat Color = "cokelat" // Rp5.000
	Zaitun  Color = "zaitun"  // Rp1.000
)

var colorMarks = map[Color]string{Biru: "🟦", Ungu: "🟪", Cokelat: "🟫", Zaitun: "🟨"}

// Badge is the name with a square in the workspace's color, for chat.
func (w Workspace) Badge() string { return strings.TrimSpace(colorMarks[w.Color] + " " + w.Name) }

// Normalize fills defaults and checks w.
func (w *Workspace) Normalize() error {
	w.Name = strings.TrimSpace(w.Name)
	if w.Name == "" || len(w.Name) > 100 {
		return Errorf(ErrInvalid, "nama buku wajib diisi, maksimal 100 karakter")
	}
	if w.Kind != Personal && w.Kind != Merchant {
		return Errorf(ErrInvalid, "jenis buku harus personal atau merchant")
	}
	if w.Color == "" {
		w.Color = Biru
		if w.Kind == Personal {
			w.Color = Ungu
		}
	}
	if colorMarks[w.Color] == "" {
		return Errorf(ErrInvalid, "warna buku tidak dikenal")
	}
	if w.Timezone == "" {
		w.Timezone = "Asia/Jakarta"
	}
	if _, err := time.LoadLocation(w.Timezone); err != nil {
		return Errorf(ErrInvalid, "zona waktu tidak dikenal")
	}
	if w.DailyDocLimit < 0 || w.DailyDocLimit > 100000 {
		return Errorf(ErrInvalid, "batas harian tidak valid")
	}
	return nil
}

// Location returns the time zone of w.
func (w Workspace) Location() *time.Location {
	loc, err := time.LoadLocation(w.Timezone)
	if err != nil {
		return time.UTC
	}
	return loc
}

// Today returns the date in w's time zone at t.
func (w Workspace) Today(t time.Time) Date { return DateOf(t.In(w.Location())) }

// Channel is where a message comes from.
type Channel string

// Channels. Web is the panel; the others are bots.
const (
	Web      Channel = "web"
	WhatsApp Channel = "whatsapp"
	Telegram Channel = "telegram"
	Discord  Channel = "discord"
)

// Contact is one entry of the bot whitelist: a chat account that may use the
// bot, the user it belongs to, and the workspace its entries go to.
type Contact struct {
	ID          string
	Channel     Channel
	Handle      string // what the admin entered, normalized
	ExternalID  string // the platform's permanent id, known after the first message
	ChatID      string // where to reach them, known after the first message
	UserID      string
	WorkspaceID string
	Label       string
	Active      bool
	Draft       *Draft
	LastSeenAt  *time.Time
	CreatedAt   time.Time
}

var (
	numericID = regexp.MustCompile(`^[0-9]{5,20}$`)
	lidShape  = regexp.MustCompile(`^lid:[0-9]{5,20}$`)
	userName  = regexp.MustCompile(`^@[a-z0-9_.]{2,32}$`)
)

// NormalizeHandle checks a whitelist entry: a phone number for WhatsApp, a
// numeric id or a user name for Telegram and Discord. User names get a
// leading @ and lower case.
func NormalizeHandle(ch Channel, s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	switch ch {
	case WhatsApp:
		if lidShape.MatchString(s) {
			return s, nil // WhatsApp hid the number; the admin panel offers this id
		}
		return NormalizePhone(s)
	case Telegram, Discord:
		if numericID.MatchString(s) {
			return s, nil
		}
		s = "@" + strings.TrimPrefix(s, "@")
		if userName.MatchString(s) {
			return s, nil
		}
		return "", Errorf(ErrInvalid, "isi username atau ID angka")
	}
	return "", Errorf(ErrInvalid, "kanal tidak dikenal")
}

// UnknownSender wrote to the bot without being on the whitelist.
type UnknownSender struct {
	Channel      Channel
	ExternalID   string
	Handle       string
	Name         string
	MessageCount int
	LastSeenAt   time.Time
}
