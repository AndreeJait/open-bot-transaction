package service

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
)

// This file understands short Indonesian and English chat with plain rules.
// What it is not sure about goes to the language model, or back to the
// person as a question: money is never recorded on a guess.

func set(s string) map[string]bool {
	m := map[string]bool{}
	for w := range strings.FieldsSeq(s) {
		m[w] = true
	}
	return m
}

var (
	explicitIncome  = set("masuk pemasukan income")
	explicitExpense = set("keluar pengeluaran expense")

	incomeWords = set(`masuk pemasukan income terima diterima nerima dapat dapet jual jualan penjualan laku terjual bonus thr
		untung refund cashback dividen ditransfer dibayar received got sold sale sales earned`)
	leadIncome          = set("in")
	leadExpense         = set("out")
	personalIncomeWords = set("gaji gajian salary")
	expenseWords        = set(`keluar pengeluaran expense beli bayar byr belanja makan minum jajan isi ngisi bensin topup sewa cicilan nyicil kirim
		transfer tf kasih sedekah donasi kulakan ongkir parkir spent spend buy bought pay paid`)
	transferWords = set("transfer tf kiriman kirim")
	fromWords     = set("dari from")

	// unsureWords mark questions, plans and things that did not happen.
	unsureWords = set(`berapa kalau kalo apakah apa bagaimana gimana kapan kenapa mengapa bisa bisakah boleh harusnya
		mau akan rencana rencananya pengen ingin nanti besok lusa target budget anggaran hutang utang
		tidak tak gak ga nggak enggak ngga jangan belum batal jadinya
		how what if when why should could would can will want plan planning tomorrow not dont didnt`)

	reportWords  = set("laporan rekap ringkasan saldo report summary laba omzet omset profit balance")
	askWords     = set("berapa how much total cek lihat show")
	moneyTopics  = set("pengeluaran pemasukan keluar masuk habis jajan spent spend expense expenses income jual penjualan untung uang")
	reportFiller = set(`laporan rekap ringkasan saldo report summary laba omzet omset profit balance berapa how much total cek lihat show
		pengeluaran pemasukan keluar masuk habis spent spend expense expenses income uang untung
		hari ini today kemarin yesterday minggu week bulan month tahun year lalu kemaren last this the my i did have is what
		aku saya ku gue gw dong ya sih tolong please untuk buat di for in of me keuangan money semua aja saja yang`)

	noise = set("masuk keluar pemasukan pengeluaran income expense kemarin yesterday tadi catat catatkan tolong")
)

func orderedWords(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

func hasAny(words []string, set map[string]bool) bool {
	return slices.ContainsFunc(words, func(w string) bool { return set[w] })
}

// kindOf finds income or expense in a sentence: the first word that says so
// wins ("bayar gaji" is an expense). It returns "" if no word does.
func kindOf(text string, ws domain.WorkspaceKind) domain.Kind {
	t := strings.TrimSpace(text)
	if strings.HasPrefix(t, "+") {
		return domain.Income
	}
	if strings.HasPrefix(t, "-") {
		return domain.Expense
	}
	words := orderedWords(t)
	// "in 50k sold coffee": only as the first word, since "in" is common.
	if len(words) > 0 && leadIncome[words[0]] {
		return domain.Income
	}
	if len(words) > 0 && leadExpense[words[0]] {
		return domain.Expense
	}
	for _, w := range words {
		switch {
		case transferWords[w] && hasAny(words, fromWords):
			return domain.Income
		case incomeWords[w], ws == domain.Personal && personalIncomeWords[w]:
			return domain.Income
		case expenseWords[w]:
			return domain.Expense
		}
	}
	return ""
}

var splitter = regexp.MustCompile(`(?i)\s*(?:\n|;|,\s|\s+dan\s+|\s+and\s+|\s+terus\s+|\s+lalu\s+|\s\+\s)\s*`)

// parsed is what the rules made of a message with money in it.
type parsed struct {
	Entries []Entry // Kind is "" where no word said it
	Unsure  bool    // a question, a plan, or too tangled for rules
}

// parseEntries reads messages like "beli kopi 25rb dan roti 10rb". ok is
// false if there is no money in the text.
func parseEntries(text string, ws domain.Workspace, today domain.Date) (p parsed, ok bool) {
	all := domain.FindMoney(text)
	if len(all) == 0 {
		return p, false
	}
	words := orderedWords(text)
	p.Unsure = strings.Contains(text, "?") || hasAny(words, unsureWords) || len(words) > 25
	parts := []string{text}
	if len(all) > 1 {
		parts = slices.DeleteFunc(splitter.Split(text, -1), func(s string) bool { return strings.TrimSpace(s) == "" })
	}
	date := today
	if slices.Contains(words, "kemarin") || slices.Contains(words, "kemaren") || slices.Contains(words, "yesterday") {
		date = today.Add(-1)
	}
	if d := writtenDate(text); d != "" && d <= today {
		date = d
	}
	prev := domain.Kind("")
	for _, part := range parts {
		m := domain.FindMoney(part)
		if len(m) != 1 {
			// Two amounts in one part ("dari 50rb jadi 40rb"), or a part
			// without one: rules cannot tell what belongs together.
			return parsed{Unsure: true}, true
		}
		k := kindOf(part, ws.Kind)
		if k == "" {
			k = prev
		}
		prev = k
		p.Entries = append(p.Entries, Entry{Kind: k, Amount: m[0].Amount, Description: describe(part[:m[0].Start] + " " + part[m[0].End:]), Date: date})
	}
	if ws.Kind == domain.Personal && !p.Unsure {
		for i := range p.Entries {
			if p.Entries[i].Kind == "" {
				p.Entries[i].Kind = domain.Expense // "kopi 25rb"
			}
		}
	}
	return p, true
}

var writtenDateRe = regexp.MustCompile(`\b(\d{1,2})[-/](\d{1,2})[-/](20\d\d)\b`)

func writtenDate(s string) domain.Date {
	m := writtenDateRe.FindStringSubmatch(s)
	if m == nil {
		return ""
	}
	d, err := domain.ParseDate(fmt.Sprintf("%s-%02s-%02s", m[3], m[2], m[1]))
	if err != nil {
		return ""
	}
	return d
}

// describe cleans what is left of a sentence without its amount.
func describe(s string) string {
	for _, w := range []string{"in ", "out "} {
		if t := strings.TrimSpace(s) + " "; len(t) > len(w) && strings.EqualFold(t[:len(w)], w) {
			s = t[len(w):]
			break
		}
	}
	s = writtenDateRe.ReplaceAllString(s, " ")
	var out []string
	for w := range strings.FieldsSeq(s) {
		if noise[strings.ToLower(strings.Trim(w, ".,:;!+-"))] || strings.Trim(w, ".,:;!+-=@") == "" {
			continue
		}
		out = append(out, w)
	}
	for len(out) > 0 && slices.Contains([]string{"sebesar", "senilai", "seharga", "for", "rp", "harga"}, strings.ToLower(out[len(out)-1])) {
		out = out[:len(out)-1]
	}
	s = strings.Trim(strings.Join(out, " "), " .,:;-+")
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return ""
	}
	return string(unicode.ToUpper(r)) + s[n:]
}

// parsePeriod finds "minggu lalu" and the like. The default is this month.
func parsePeriod(words []string) string {
	has := func(l ...string) bool {
		return slices.ContainsFunc(l, func(w string) bool { return slices.Contains(words, w) })
	}
	last := has("lalu", "kemarin", "kemaren", "last")
	switch {
	case has("minggu", "week"):
		if last {
			return "last_week"
		}
		return "this_week"
	case has("bulan", "month"):
		if last {
			return "last_month"
		}
		return "this_month"
	case has("tahun", "year"):
		return "this_year"
	case has("kemarin", "kemaren", "yesterday"):
		return "yesterday"
	case has("today", "hari"):
		return "today"
	}
	return "this_month"
}

// periodDays turns a period name into days.
func periodDays(name string, today domain.Date) (domain.Period, string) {
	switch name {
	case "today":
		return domain.Period{From: today, To: today}, "Hari ini"
	case "yesterday":
		return domain.Period{From: today.Add(-1), To: today.Add(-1)}, "Kemarin"
	case "this_week":
		return domain.WeekOf(today), "Minggu ini"
	case "last_week":
		return domain.WeekOf(today.Add(-7)), "Minggu lalu"
	case "last_month":
		return domain.MonthOf(domain.MonthOf(today).From.Add(-1)), "Bulan lalu"
	case "this_year":
		y := string(today[:4])
		return domain.Period{From: domain.Date(y + "-01-01"), To: domain.Date(y + "-12-31")}, "Tahun ini"
	}
	return domain.MonthOf(today), "Bulan ini"
}

// parseReport reports whether the text asks for totals, and whether every
// word was understood. "Berapa pengeluaran kopi bulan ini" is a report, but
// "kopi" is not something the plain report answers.
func parseReport(text string) (period string, isReport, complete bool) {
	words := orderedWords(text)
	if len(words) == 0 || len(domain.FindMoney(text)) > 0 ||
		!hasAny(words, reportWords) && (!hasAny(words, askWords) || !hasAny(words, moneyTopics)) {
		return "", false, false
	}
	rest := slices.DeleteFunc(slices.Clone(words), func(w string) bool { return reportFiller[w] })
	return parsePeriod(words), true, len(rest) == 0
}

// answer is a reply to "income or expense?".
type answer struct {
	Kind    domain.Kind
	Discard bool
	Code    string
	Amount  int64
}

var codeRe = regexp.MustCompile(`^[a-z][2-9][a-z]$`)

// parseAnswer reads "1", "keluar K7Q" or "masuk 52rb". ok is false if the
// text has anything else in it.
func parseAnswer(text string) (a answer, ok bool) {
	money := domain.FindMoney(text)
	if len(money) > 1 {
		return a, false
	}
	if len(money) == 1 {
		a.Amount = money[0].Amount
		text = text[:money[0].Start] + " " + text[money[0].End:]
	}
	decided := false
	for _, w := range orderedWords(text) {
		switch {
		case !decided && (w == "1" || w == "in" || explicitIncome[w]):
			a.Kind, decided = domain.Income, true
		case !decided && (w == "2" || w == "out" || explicitExpense[w]):
			a.Kind, decided = domain.Expense, true
		case !decided && (w == "3" || w == "buang" || w == "abaikan" || w == "discard"):
			a.Discard, decided = true, true
		case a.Code == "" && codeRe.MatchString(w):
			a.Code = strings.ToUpper(w)
		default:
			return a, false
		}
	}
	return a, decided
}

// captionKind is the kind a caption says in so many words.
func captionKind(caption string) domain.Kind {
	words := orderedWords(caption)
	in, out := hasAny(words, explicitIncome), hasAny(words, explicitExpense)
	switch {
	case in && !out:
		return domain.Income
	case out && !in:
		return domain.Expense
	}
	return ""
}

func captionText(caption string) string { return describe(caption) }
