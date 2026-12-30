package service

import (
	"fmt"
	"strings"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
)

// This file holds what the bot says. Texts are Indonesian; Lang.T gives the
// English from domain/lang.go.

var monthNames = map[domain.Lang][]string{
	domain.Indonesian: {"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"},
	domain.English:    {"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
}

func day(l domain.Lang, d domain.Date) string {
	t := d.Time()
	return fmt.Sprintf("%d %s %d", t.Day(), monthNames[l][t.Month()-1], t.Year())
}

func kindName(l domain.Lang, k domain.Kind) string {
	if k == domain.Income {
		return l.T("Pemasukan")
	}
	return l.T("Pengeluaran")
}

func helpMessage(l domain.Lang, ws domain.Workspace) Message {
	return Message{Text: l.T(domain.HelpText) + "\n\n" + l.T("Buku aktif: %s", ws.Badge())}
}

func questionButtons(l domain.Lang, prefix string) [][]Button {
	return [][]Button{
		{{"⬇️ " + l.T("Pemasukan"), prefix + "|income"}, {"⬆️ " + l.T("Pengeluaran"), prefix + "|expense"}},
		{{"🗑 " + l.T("Buang"), prefix + "|discard"}},
	}
}

var reasonText = map[string]string{
	"amount_missing":          "jumlah tidak terbaca",
	"amounts_do_not_add_up":   "jumlah + admin tidak sama dengan total",
	"reference_date_mismatch": "tanggal di nomor referensi beda dengan tanggal slip",
}

var partText = map[string]string{"receiver": "nama penerima", "sender": "nama pengirim", "reference": "nomor referensi",
	"amount": "jumlah", "total": "total", "merchant": "nama toko"}

// warnings are the review reasons worth a person's attention. The OCR flags
// every receipt and every bank it was not tested on; a person sees and
// decides on each document anyway, so those are left out.
func warnings(l domain.Lang, r domain.Reading) []string {
	var out []string
	for _, reason := range r.ReviewReasons {
		if t, ok := reasonText[reason]; ok {
			out = append(out, l.T(t))
		} else if f, ok := strings.CutSuffix(reason, "_incomplete"); ok {
			name := partText[f]
			if name == "" {
				name = "isi slip"
			}
			out = append(out, l.T("sebagian %s mungkin tidak terbaca", l.T(name)))
		}
	}
	if r.AmountFor(domain.Expense) == 0 && len(out) == 0 {
		out = append(out, l.T(reasonText["amount_missing"]))
	}
	return out
}

func documentMessage(l domain.Lang, d domain.Document) Message {
	if d.Status == domain.DocFailed {
		return Message{Text: l.T("❌ %s (%s). Coba foto ulang yang lebih jelas, atau ketik saja, misalnya \"belanja 50rb\".", l.T(d.Error), d.Code)}
	}
	r := d.Reading
	var b strings.Builder
	name := r.Merchant
	if name == "" && r.Provider != "" {
		name = "Slip " + r.Provider
	}
	if name == "" {
		name = l.T("Dokumen")
	}
	fmt.Fprintf(&b, "🧾 %s · %s\n", name, l.T("kode %s", d.Code))
	line := func(label string, v *int64) {
		if v != nil {
			fmt.Fprintf(&b, "%s: %s\n", l.T(label), domain.Rupiah(*v))
		}
	}
	line("Jumlah", r.Amount)
	line("Admin", r.Fee)
	line("Total", r.Total)
	if r.Sender != "" {
		b.WriteString(l.T("Dari") + ": " + r.Sender + "\n")
	}
	if r.Receiver != "" {
		b.WriteString(l.T("Ke") + ": " + r.Receiver + "\n")
	}
	if r.Reference != "" {
		b.WriteString("Ref: " + r.Reference + "\n")
	}
	if r.Date != "" {
		b.WriteString(l.T("Tanggal") + ": " + day(l, r.Date) + "\n")
	}
	for i, it := range r.Items {
		if i == 8 {
			b.WriteString(l.T("… dan %d barang lagi", len(r.Items)-i) + "\n")
			break
		}
		b.WriteString("• ")
		if it.Qty != nil {
			fmt.Fprintf(&b, "%dx ", *it.Qty)
		}
		b.WriteString(it.Name)
		if it.Price != nil {
			b.WriteString(" " + domain.Rupiah(*it.Price))
		}
		b.WriteString("\n")
	}
	if d.DuplicateOf != "" {
		b.WriteString("⚠️ " + l.T("Nomor referensi ini sudah pernah dikirim. Buang kalau dobel.") + "\n")
	}
	if sent := domain.DateOf(d.CreatedAt); r.Date != "" && (r.Date < sent.Add(-366) || r.Date > sent.Add(1)) {
		b.WriteString("⚠️ " + l.T("Tanggal slip terlalu jauh, jadi dicatat dengan tanggal hari ini") + "\n")
	}
	for _, w := range warnings(l, r) {
		b.WriteString("⚠️ " + strings.ToUpper(w[:1]) + w[1:] + "\n")
	}
	if r.AmountFor(domain.Expense) == 0 {
		return Message{Text: b.String() + "\n" + l.T("Balas dengan jumlahnya, misalnya: keluar 52rb %s", d.Code)}
	}
	return Message{Text: b.String() + "\n" + l.T("Ini pemasukan atau pengeluaran?"),
		Hint:    l.T("Balas 1 = pemasukan, 2 = pengeluaran, 3 = buang."),
		Buttons: questionButtons(l, "doc|"+d.ID)}
}

func transactionLine(l domain.Lang, t domain.Transaction) string {
	icon := "⬆️"
	if t.Kind == domain.Income {
		icon = "⬇️"
	}
	s := fmt.Sprintf("%s %s %s · %s", icon, kindName(l, t.Kind), domain.Rupiah(t.Amount), l.Category(t.Category))
	if t.Description != "" {
		s += "\n" + t.Description
	}
	return s
}

func recordedMessage(l domain.Lang, ws domain.Workspace, list ...domain.Transaction) Message {
	lines := make([]string, len(list))
	for i, t := range list {
		lines[i] = transactionLine(l, t)
	}
	m := Message{Text: "✅ " + l.T("Tercatat di %s", ws.Badge()) + "\n" + strings.Join(lines, "\n") + "\n" + l.T("Tanggal") + ": " + day(l, list[0].OccurredOn)}
	if len(list) == 1 {
		m.Hint = l.T("Salah? Balas: batal")
		m.Buttons = [][]Button{{{"↩️ " + l.T("Batalkan"), "undo|" + list[0].ID}}}
	}
	return m
}

func draftMessage(l domain.Lang, d domain.Draft) Message {
	what := domain.Rupiah(d.Amount)
	if d.Description != "" {
		what = d.Description + " " + what
	}
	return Message{Text: "📝 " + what + " · " + l.T("kode %s", d.Code) + "\n\n" + l.T("Ini pemasukan atau pengeluaran?"),
		Hint:    l.T("Balas 1 = pemasukan, 2 = pengeluaran, 3 = batal."),
		Buttons: questionButtons(l, "draft|"+d.Code)}
}

func reportMessage(l domain.Lang, ws domain.Workspace, title string, r domain.Report) Message {
	var b strings.Builder
	days := day(l, r.Period.From)
	if r.Period.To != r.Period.From {
		days += " – " + day(l, r.Period.To)
	}
	fmt.Fprintf(&b, "📊 %s · %s\n%s\n\n", ws.Badge(), l.T(title), days)
	fmt.Fprintf(&b, "⬇️ %s: %s (%d)\n⬆️ %s: %s (%d)\n", kindName(l, domain.Income), domain.Rupiah(r.Income.Amount), r.Income.Count, kindName(l, domain.Expense), domain.Rupiah(r.Expense.Amount), r.Expense.Count)
	fmt.Fprintf(&b, "%s: %s\n", l.T("Selisih"), domain.Rupiah(r.Net()))
	top := func(title string, k domain.Kind) {
		n := 0
		for _, c := range r.Categories {
			if c.Kind != k || n == 3 {
				continue
			}
			if n == 0 {
				b.WriteString("\n" + l.T(title) + "\n")
			}
			n++
			fmt.Fprintf(&b, "%d. %s %s\n", n, l.Category(c.Category), domain.Rupiah(c.Amount))
		}
	}
	top("Pengeluaran terbesar", domain.Expense)
	if ws.Kind == domain.Merchant {
		n := 0
		for _, it := range r.Items {
			if it.Kind != domain.Income || n == 3 {
				continue
			}
			if n == 0 {
				b.WriteString("\n" + l.T("Produk terjual (dari struk)") + "\n")
			}
			n++
			fmt.Fprintf(&b, "%d. %s ×%d %s\n", n, it.Name, it.Qty, domain.Rupiah(it.Amount))
		}
	}
	if r.Waiting > 0 {
		b.WriteString("\n⏳ " + l.T("%d dokumen belum dijawab, belum masuk hitungan. Ketik \"tunggu\".", r.Waiting))
	}
	return Message{Text: strings.TrimSpace(b.String())}
}
