package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
)

// This file is the chat side of savings goals: "target ke jepang 25jt des
// 2027", "nabung 500rb jepang", "ambil tabungan 200rb jepang", "target".

var (
	goalCommand = regexp.MustCompile(`(?i)^\s*(?:(?:saya|aku|i)\s+)?(?:(?:mau|ingin|pengen|want|set|buat|bikin|new|add|create|tambah)\s+){0,2}(?:(?:a|my)\s+)?(?:savings?\s+)?(?:target|goals?|targets)\b[\s:]*(.*)$`)
	saveCommand = regexp.MustCompile(`(?i)^\s*(?:(?:saya|aku|i|tadi|sudah|udah|just|have)\s+)*(?:tambah\s+tabungan|setor\s+tabungan|nabung|menabung|tabung|saving|saved|save)\b(.*)$`)
	takeCommand = regexp.MustCompile(`(?i)^\s*(?:(?:saya|aku|i|tadi)\s+)*(?:(?:ambil|tarik|take)\s+(?:dari\s+|from\s+)?(?:tabungan|savings?|target|goal)|withdraw|withdrew)\b(.*)$`)
	alertOff    = regexp.MustCompile(`(?i)^\s*(?:stop|matikan|mute|turn\s+off)\s+(?:the\s+)?(?:alerts?|pengingat|reminders?)\s*$`)
	alertOn     = regexp.MustCompile(`(?i)^\s*(?:start|mulai|nyalakan|aktifkan|turn\s+on)\s+(?:the\s+)?(?:alerts?|pengingat|reminders?)\s*$`)
	goalDelete  = regexp.MustCompile(`(?i)^\s*(?:hapus|delete|remove)\s+(?:target|goals?)\b`)

	goalTopics = set("target targets goal goals tabungan savings persen persentase percent percentage progress progres")
	// goalFiller is what a plain question about goals is made of.
	goalFiller = set(`berapa how much many total cek lihat show list daftar sudah udah already reach reached tercapai terkumpul sampai kumpul
		sekarang now is are the my of for to ke di untuk buat aku saya ku i have we saya nya dong ya sih tolong please apa what are far so
		semua all go trip status gimana bagaimana kapan when apakah am on track saved nabung`)
	notSavings = set("penjualan omzet omset sales pemasukan pengeluaran spending budget anggaran")
	nameLead   = set("ke to go untuk buat for a the is adalah")
	nameTail   = set("by in di sampai sebelum pada dalam sebesar senilai of is per before until ke to for untuk")
)

const monthRe = `(jan(?:uari|uary)?|feb(?:ruari|ruary)?|mar(?:et|ch)?|apr(?:il)?|mei|may|jun[ie]?|jul[iy]?|agu(?:stus|st)?|aug(?:ust)?|sep(?:t(?:ember)?)?|o[kc]t(?:ober)?|nov(?:ember)?|de[sc](?:ember)?)`

const leadRe = `(?i)\b(?:(?:sampai|sebelum|pada|di|bulan|akhir|tahun|tanggal|by|before|until|in|end|of|on|deadline|tenggat)\s+)*`

var (
	monthOf = map[string]time.Month{"jan": 1, "feb": 2, "mar": 3, "apr": 4, "mei": 5, "may": 5, "jun": 6, "jul": 7, "agu": 8, "aug": 8,
		"sep": 9, "okt": 10, "oct": 10, "nov": 11, "des": 12, "dec": 12}

	deadlineForms = []struct {
		re   *regexp.Regexp
		read func(m []string, today domain.Date) domain.Date
	}{
		{regexp.MustCompile(leadRe + `(20\d\d)-(\d\d)-(\d\d)\b`), func(m []string, _ domain.Date) domain.Date { return ymd(m[1], m[2], m[3]) }},
		{regexp.MustCompile(leadRe + `(\d{1,2})[-/](\d{1,2})[-/](20\d\d)\b`), func(m []string, _ domain.Date) domain.Date { return ymd(m[3], m[2], m[1]) }},
		{regexp.MustCompile(leadRe + `(\d{1,2})\s+` + monthRe + `\s+(20\d\d)\b`), func(m []string, _ domain.Date) domain.Date {
			return ymd(m[3], strconv.Itoa(int(month(m[2]))), m[1])
		}},
		{regexp.MustCompile(leadRe + monthRe + `\s+(20\d\d)\b`), func(m []string, _ domain.Date) domain.Date {
			return monthEnd(m[2], month(m[1]))
		}},
		{regexp.MustCompile(`(?i)\b(?:dalam\s+|in\s+|within\s+)?(\d{1,3})\s+(minggu|weeks?|bulan|months?|tahun|years?)(?:\s+(?:lagi|from\s+now))?\b`), func(m []string, today domain.Date) domain.Date {
			n, _ := strconv.Atoi(m[1])
			t := today.Time()
			switch strings.ToLower(m[2])[0] {
			case 'm': // minggu, month
				if strings.HasPrefix(strings.ToLower(m[2]), "minggu") {
					return today.Add(7 * n)
				}
				return addMonths(t, n)
			case 'w':
				return today.Add(7 * n)
			case 'b':
				return addMonths(t, n)
			}
			return addMonths(t, 12*n)
		}},
		{regexp.MustCompile(`(?i)\b(?:sampai\s+|sebelum\s+|by\s+|before\s+)?(?:akhir\s+tahun\s+depan|tahun\s+depan|(?:the\s+)?end\s+of\s+next\s+year|next\s+year)\b`), func(_ []string, today domain.Date) domain.Date {
			return monthEnd(strconv.Itoa(today.Time().Year()+1), 12)
		}},
		{regexp.MustCompile(`(?i)\b(?:sampai\s+|sebelum\s+|by\s+|before\s+)?(?:akhir\s+tahun(?:\s+ini)?|(?:the\s+)?end\s+of\s+(?:the\s+|this\s+)?year)\b`), func(_ []string, today domain.Date) domain.Date {
			return monthEnd(strconv.Itoa(today.Time().Year()), 12)
		}},
		{regexp.MustCompile(`(?i)\b(?:(?:sampai|sebelum|bulan|by|before|until)\s+)+` + monthRe + `\b`), func(m []string, today domain.Date) domain.Date {
			d := monthEnd(strconv.Itoa(today.Time().Year()), month(m[1]))
			if d <= today {
				d = monthEnd(strconv.Itoa(today.Time().Year()+1), month(m[1]))
			}
			return d
		}},
		{regexp.MustCompile(leadRe + `(20\d\d)\b`), func(m []string, _ domain.Date) domain.Date { return monthEnd(m[1], 12) }},
	}
)

func month(s string) time.Month { return monthOf[strings.ToLower(s)[:3]] }

func ymd(y, m, d string) domain.Date { return domain.Date(fmt.Sprintf("%s-%02s-%02s", y, m, d)) }

func monthEnd(year string, m time.Month) domain.Date {
	return domain.MonthOf(ymd(year, strconv.Itoa(int(m)), "1")).To
}

// addMonths moves t by n months; the 31st becomes the last day of a shorter
// month.
func addMonths(t time.Time, n int) domain.Date {
	first := time.Date(t.Year(), t.Month()+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
	last := domain.MonthOf(domain.DateOf(first)).To
	return min(domain.DateOf(first.AddDate(0, 0, t.Day()-1)), last)
}

// parseDeadline finds a day to be done by, and returns the text without it.
// A month or year means its last day.
func parseDeadline(text string, today domain.Date) (domain.Date, string) {
	for _, f := range deadlineForms {
		if at := f.re.FindStringSubmatchIndex(text); at != nil {
			return f.read(f.re.FindStringSubmatch(text), today), text[:at[0]] + " " + text[at[1]:]
		}
	}
	return "", text
}

// parseGoal reads what follows "target". Target is 0 if there is no amount,
// and several is true if there is more than one.
func parseGoal(text string, today domain.Date) (g NewGoal, several bool) {
	money := domain.FindMoney(text)
	if len(money) > 1 {
		return g, true
	}
	if len(money) == 1 {
		g.Target = money[0].Amount
		text = text[:money[0].Start] + " | " + text[money[0].End:]
	}
	g.Deadline, text = parseDeadline(text, today)
	var out []string
	for w := range strings.FieldsSeq(strings.ReplaceAll(text, "|", " ")) {
		w = strings.Trim(w, ".,:;!?=\"")
		if w == "" || len(out) == 0 && nameLead[strings.ToLower(w)] {
			continue
		}
		out = append(out, w)
	}
	for len(out) > 0 && nameTail[strings.ToLower(out[len(out)-1])] {
		out = out[:len(out)-1]
	}
	g.Name = strings.Join(out, " ")
	return g, false
}

// findGoals returns the goals a text names. All words of a name count more
// than some of them.
func findGoals(goals []domain.Goal, text string) []domain.Goal {
	said := domain.Words(text)
	best := 0
	var out []domain.Goal
	for _, g := range goals {
		score, all := 0, true
		for w := range domain.Words(g.Name) {
			if said[w] && !goalFiller[w] && !goalTopics[w] {
				score += 2
			} else if !said[w] {
				all = false
			}
		}
		if score > 0 && all {
			score++
		}
		switch {
		case score == 0 || score < best:
		case score > best:
			best, out = score, []domain.Goal{g}
		default:
			out = append(out, g)
		}
	}
	return out
}

// goal answers messages about savings goals. handled is false if the text
// is about something else.
func (t *turn) goal(ctx context.Context, text string) (_ Message, handled bool, _ error) {
	done := func(m Message, err error) (Message, bool, error) { return m, true, err }
	words := orderedWords(text)
	hasMoney := len(domain.FindMoney(text)) > 0
	switch {
	case alertOff.MatchString(text), alertOn.MatchString(text):
		on := alertOn.MatchString(text)
		if err := t.accounts.SetAlerts(ctx, t.user.ID, on); err != nil {
			return done(Message{}, err)
		}
		if on {
			return done(Message{Text: t.lang.T("🔔 Oke, saya kabari kalau ada target yang tertinggal.")}, nil)
		}
		return done(Message{Text: t.lang.T("🔕 Oke, saya tidak akan mengingatkan soal target lagi. Balas \"mulai alert\" untuk menyalakannya.")}, nil)
	case goalDelete.MatchString(text):
		return done(Message{Text: t.lang.T("Target dihapus lewat panel web, di halaman Target.")}, nil)
	}
	if strings.Contains(text, "?") && hasMoney {
		return Message{}, false, nil
	}
	if m := saveCommand.FindStringSubmatch(text); m != nil && hasMoney {
		return done(t.save(ctx, m[1], 1))
	}
	if m := takeCommand.FindStringSubmatch(text); m != nil && hasMoney {
		return done(t.save(ctx, m[1], -1))
	}
	if m := goalCommand.FindStringSubmatch(text); m != nil && hasMoney {
		return done(t.newGoal(ctx, m[1]))
	}
	if hasMoney || !hasAny(words, goalTopics) {
		return Message{}, false, nil
	}

	goals, err := t.goals.List(ctx, t.ws)
	if err != nil {
		return done(Message{}, err)
	}
	named := findGoals(goals, text)
	list := func() (Message, error) {
		if len(named) > 0 {
			return goalsMessage(t.lang, t.ws, named, t.today), nil
		}
		return goalsMessage(t.lang, t.ws, goals, t.today), nil
	}
	names := map[string]bool{}
	for _, g := range named {
		for w := range domain.Words(g.Name) {
			names[w] = true
		}
	}
	rest := slices.DeleteFunc(slices.Clone(words), func(w string) bool { return goalTopics[w] || goalFiller[w] || reportFiller[w] || names[w] })
	switch {
	case len(rest) == 0:
		return done(list())
	case goalCommand.MatchString(text) && len(named) == 0 && !strings.Contains(text, "?"):
		// "target ke jepang", and there is no such goal yet.
		return done(Message{Text: t.lang.T("Berapa targetnya? Kirim dengan jumlah, dan tenggat kalau ada. Misalnya: target ke Jepang 25jt des %d", t.today.Time().Year()+1)}, nil)
	}
	return done(t.ask(ctx, text, list))
}

func (t *turn) newGoal(ctx context.Context, text string) (Message, error) {
	if hasAny(orderedWords(text), notSavings) {
		return Message{Text: t.lang.T("Target di sini untuk menabung. Target penjualan dan batas pengeluaran belum ada.")}, nil
	}
	n, several := parseGoal(text, t.today)
	if several {
		return Message{Text: t.lang.T("Tulis satu jumlah saja untuk target, misalnya: target ke Jepang 25jt des %d", t.today.Time().Year()+1)}, nil
	}
	if n.Name == "" {
		return Message{Text: t.lang.T("Target untuk apa? Tulis namanya juga, misalnya: target ke Jepang 25jt des %d", t.today.Time().Year()+1)}, nil
	}
	g, err := t.goals.Create(ctx, t.ws, t.user.ID, t.in.Channel, n)
	if err != nil {
		return Message{}, err
	}
	m := Message{Text: "✅ " + t.lang.T("Target baru di %s", t.ws.Badge()) + "\n\n" + goalText(t.lang, g, t.today) + "\n\n" +
		t.lang.T("Setiap menyisihkan uang, kirim: nabung 500rb %s", strings.ToLower(g.Name))}
	if g.Deadline == "" {
		m.Text += "\n" + t.lang.T("Belum ada tenggat, jadi saya belum bisa bilang kalau tertinggal. Tambahkan di panel web.")
	}
	m.Hint = t.lang.T("Salah? Balas: batal")
	m.Buttons = [][]Button{{{"↩️ " + t.lang.T("Batalkan"), "goal|" + g.ID}}}
	return m, nil
}

// save puts money into the goal that text names, or takes it out.
func (t *turn) save(ctx context.Context, text string, sign int64) (Message, error) {
	goals, err := t.goals.List(ctx, t.ws)
	if err != nil {
		return Message{}, err
	}
	money := domain.FindMoney(text)
	if len(money) != 1 {
		return Message{Text: t.lang.T("Tulis satu jumlah saja, misalnya: nabung 500rb jepang")}, nil
	}
	if len(goals) == 0 {
		return Message{Text: t.lang.T("Belum ada target di %s. Buat dulu, misalnya: target ke Jepang 25jt des %d", t.ws.Badge(), t.today.Time().Year()+1)}, nil
	}
	left := text[:money[0].Start] + " " + text[money[0].End:]
	found := findGoals(goals, left)
	if len(found) == 0 && len(goals) == 1 && !slices.ContainsFunc(orderedWords(left), func(w string) bool { return !goalFiller[w] && !goalTopics[w] }) {
		found = goals // "nabung 500rb", and there is only one goal
	}
	if len(found) != 1 {
		names := make([]string, len(goals))
		for i, g := range goals {
			names[i] = "• " + g.Name
		}
		return Message{Text: t.lang.T("Untuk target yang mana? Sebut namanya, misalnya: nabung 500rb %s", strings.ToLower(goals[0].Name)) + "\n" + strings.Join(names, "\n")}, nil
	}
	g, e, err := t.goals.Save(ctx, t.ws, t.user.ID, t.in.Channel, found[0].ID, sign*money[0].Amount)
	if err != nil {
		return Message{}, err
	}
	m := Message{Text: "✅ " + entryText(t.lang, g, e) + " · " + t.ws.Badge() + "\n\n" + goalText(t.lang, g, t.today)}
	if before := g.Saved - e.Amount; before < g.Target && g.Saved >= g.Target {
		m.Text = "🎉 " + t.lang.T("Target %s tercapai!", g.Name) + "\n\n" + m.Text
	}
	m.Hint = t.lang.T("Salah? Balas: batal")
	m.Buttons = [][]Button{{{"↩️ " + t.lang.T("Batalkan"), "saved|" + g.ID + "|" + e.ID}}}
	return m, nil
}

// undoGoal takes back money that was put into a goal, or a new goal with
// nothing in it.
func (t *turn) undoGoal(ctx context.Context, goalID, entryID string) (Message, error) {
	if entryID != "" {
		g, e, err := t.goals.DeleteEntry(ctx, t.ws, goalID, entryID)
		if errors.Is(err, domain.ErrNotFound) {
			return Message{Text: t.lang.T("Catatan itu sudah tidak ada.")}, nil
		}
		if err != nil {
			return Message{}, err
		}
		return Message{Text: t.lang.T("↩️ Dibatalkan: %s", entryText(t.lang, g, e)) + "\n\n" + goalText(t.lang, g, t.today)}, nil
	}
	entries, err := t.goals.Entries(ctx, t.ws, goalID)
	if errors.Is(err, domain.ErrNotFound) {
		return Message{Text: t.lang.T("Catatan itu sudah tidak ada.")}, nil
	}
	if err != nil {
		return Message{}, err
	}
	if len(entries) > 0 {
		return Message{Text: t.lang.T("Target ini sudah ada tabungannya. Hapus lewat panel web, di halaman Target.")}, nil
	}
	g, err := t.goals.repo.GetGoal(ctx, t.ws.ID, goalID)
	if err != nil {
		return Message{}, err
	}
	return Message{Text: t.lang.T("↩️ Dibatalkan: %s", t.lang.T("target %s", g.Name))}, t.goals.Delete(ctx, t.ws, goalID)
}

// Messages.

func entryText(l domain.Lang, g domain.Goal, e domain.GoalEntry) string {
	if e.Amount < 0 {
		return l.T("Diambil %s dari %s", domain.Rupiah(-e.Amount), g.Name)
	}
	return l.T("Nabung %s untuk %s", domain.Rupiah(e.Amount), g.Name)
}

// goalText shows one goal: a bar, the figures, and whether it is in time.
func goalText(l domain.Lang, g domain.Goal, today domain.Date) string {
	p := g.Progress(today)
	full := int(min(p.Percent/10, 10))
	lines := []string{
		fmt.Sprintf("🎯 %s · %d%%", g.Name, p.Percent),
		strings.Repeat("▓", full) + strings.Repeat("░", 10-full),
		l.T("%s dari %s", domain.Rupiah(g.Saved), domain.Rupiah(g.Target)),
	}
	add := func(s string) { lines = append(lines, s) }
	if p.Status == domain.GoalReached {
		add("🎉 " + l.T("Sudah tercapai"))
		return strings.Join(lines, "\n")
	}
	switch {
	case p.Status == domain.GoalOverdue:
		add("⚠️ " + l.T("Tenggatnya %s sudah lewat, masih kurang %s", day(l, g.Deadline), domain.Rupiah(g.Target-g.Saved)))
	case g.Deadline != "":
		add(l.T("Tenggat: %s (%d hari lagi)", day(l, g.Deadline), p.DaysLeft))
		if p.Status == domain.GoalBehind {
			add("⚠️ " + l.T("Tertinggal %s dari rencana", domain.Rupiah(p.Behind)))
		}
		if p.DaysLeft > 30 {
			add(l.T("Supaya sampai: %s per bulan", domain.Rupiah(p.PerMonth)))
		} else {
			add(l.T("Masih kurang: %s", domain.Rupiah(p.PerMonth)))
		}
	}
	return strings.Join(lines, "\n")
}

func goalsMessage(l domain.Lang, ws domain.Workspace, goals []domain.Goal, today domain.Date) Message {
	if len(goals) == 0 {
		return Message{Text: l.T("Belum ada target di %s. Buat dulu, misalnya: target ke Jepang 25jt des %d", ws.Badge(), today.Time().Year()+1)}
	}
	parts := []string{l.T("Target di %s", ws.Badge())}
	for i, g := range goals {
		if i == 10 {
			parts = append(parts, l.T("… dan %d target lagi di panel web", len(goals)-i))
			break
		}
		parts = append(parts, goalText(l, g, today))
	}
	return Message{Text: strings.Join(parts, "\n\n")}
}

func alertMessage(l domain.Lang, ws domain.Workspace, goals []domain.Goal, today domain.Date) Message {
	parts := []string{"🔔 " + l.T("Pengingat target di %s", ws.Badge())}
	for i, g := range goals {
		if i == 10 {
			break
		}
		text := goalText(l, g, today)
		if g.Progress(today).Status == domain.GoalOpen {
			text += "\n" + l.T("Belum ada tabungan baru sejak %s", day(l, domain.DateOf(g.LastSavedAt.In(ws.Location()))))
		}
		parts = append(parts, text)
	}
	name := strings.ToLower(goals[0].Name)
	if utf8.RuneCountInString(name) > 30 {
		name = strings.Fields(name)[0]
	}
	parts = append(parts, l.T("Sudah menyisihkan uang? Kirim: nabung 500rb %s\nTidak mau diingatkan? Kirim: stop alert", name))
	return Message{Text: strings.Join(parts, "\n\n")}
}
