package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

// Date is a calendar day, "2026-12-30". Dates compare as strings.
type Date string

// DateOf returns the day of t, in t's own time zone.
func DateOf(t time.Time) Date { return Date(t.Format(time.DateOnly)) }

// ParseDate reads "2026-12-30".
func ParseDate(s string) (Date, error) {
	if _, err := time.Parse(time.DateOnly, s); err != nil {
		return "", Errorf(ErrInvalid, "tanggal harus berbentuk 2026-12-30")
	}
	return Date(s), nil
}

// Time returns midnight UTC of d.
func (d Date) Time() time.Time { t, _ := time.Parse(time.DateOnly, string(d)); return t }

// Add returns d moved by n days.
func (d Date) Add(n int) Date { return DateOf(d.Time().AddDate(0, 0, n)) }

// Kind is money coming in or going out.
type Kind string

// Kinds.
const (
	Income  Kind = "income"
	Expense Kind = "expense"
)

// Valid reports whether k is a known kind.
func (k Kind) Valid() bool { return k == Income || k == Expense }

// MaxAmount keeps sums far from overflow: one trillion rupiah.
const MaxAmount = 1_000_000_000_000

// Transaction is one line of the ledger. Amounts are whole rupiah.
type Transaction struct {
	ID          string
	WorkspaceID string
	UserID      string
	Kind        Kind
	Amount      int64
	Category    string
	Description string
	OccurredOn  Date
	Source      Channel
	DocumentID  string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Normalize fills the category and checks t.
func (t *Transaction) Normalize() error {
	if !t.Kind.Valid() {
		return Errorf(ErrInvalid, "pilih pemasukan atau pengeluaran")
	}
	if t.Amount <= 0 || t.Amount > MaxAmount {
		return Errorf(ErrInvalid, "jumlah harus lebih dari Rp0")
	}
	t.Description = cut(strings.Join(strings.Fields(t.Description), " "), 200)
	t.Category = cut(strings.Join(strings.Fields(t.Category), " "), 40)
	t.Category = CanonicalCategory(t.Category)
	if t.Category == "" {
		t.Category = GuessCategory(t.Kind, t.Description)
	}
	if _, err := ParseDate(string(t.OccurredOn)); err != nil {
		return err
	}
	return nil
}

func cut(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}

// Categories offered in the panel. People may type their own too.
var (
	ExpenseCategories = []string{"Makan & Minum", "Transportasi", "Belanja", "Tagihan", "Kesehatan", "Pendidikan",
		"Hiburan", "Keluarga", "Bahan Baku", "Stok Barang", "Gaji Karyawan", "Sewa", "Transfer", "Lainnya"}
	IncomeCategories = []string{"Penjualan", "Gaji", "Bonus", "Hadiah", "Investasi", "Transfer", "Lainnya"}
)

var categoryWords = map[Kind][]struct{ category, words string }{
	Expense: {
		{"Gaji Karyawan", "gaji upah karyawan"},
		{"Bahan Baku", "bahan baku tepung"},
		{"Stok Barang", "stok stock kulakan supplier grosir restock"},
		{"Sewa", "sewa kos kost kontrakan rent"},
		{"Tagihan", "listrik pln pdam air internet wifi pulsa kuota token indihome bpjs pajak cicilan bill"},
		{"Transportasi", "bensin pertamax pertalite gojek grab ojek ojol parkir tol taksi taxi kereta bus krl mrt fuel transport"},
		{"Kesehatan", "obat dokter apotek rumahsakit klinik vitamin medicine doctor"},
		{"Pendidikan", "sekolah kuliah buku kursus les spp book course"},
		{"Hiburan", "bioskop nonton film game netflix spotify konser movie"},
		{"Keluarga", "orangtua ibu ayah anak popok susu"},
		{"Makan & Minum", "makan minum kopi sarapan siang malam nasi ayam bakso mie roti jajan snack teh warteg resto cafe coffee lunch dinner breakfast food"},
		{"Belanja", "belanja baju celana sepatu indomaret alfamart supermarket sabun shopee tokopedia shopping groceries"},
	},
	Income: {
		{"Penjualan", "jual jualan penjualan laku terjual pesanan order pembeli pelanggan customer sold sale sales"},
		{"Gaji", "gaji gajian salary upah"},
		{"Bonus", "bonus thr komisi"},
		{"Hadiah", "hadiah kado angpao gift"},
		{"Investasi", "dividen bunga saham deposito dividend"},
	},
}

// GuessCategory picks a category from the words of a description.
func GuessCategory(k Kind, description string) string {
	words := Words(description)
	for _, c := range categoryWords[k] {
		for _, w := range strings.Fields(c.words) {
			if words[w] {
				return c.category
			}
		}
	}
	return "Lainnya"
}

// Period is an inclusive range of days.
type Period struct{ From, To Date }

// Valid checks the order and that the range is at most about two years.
func (p Period) Valid() error {
	if _, err := ParseDate(string(p.From)); err != nil {
		return err
	}
	if _, err := ParseDate(string(p.To)); err != nil {
		return err
	}
	if p.From > p.To || p.To.Time().Sub(p.From.Time()) > 750*24*time.Hour {
		return Errorf(ErrInvalid, "rentang tanggal tidak valid (maksimal 2 tahun)")
	}
	return nil
}

// MonthOf returns the first to the last day of d's month.
func MonthOf(d Date) Period {
	t := d.Time()
	first := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	return Period{DateOf(first), DateOf(first.AddDate(0, 1, -1))}
}

// WeekOf returns Monday to Sunday of d's week.
func WeekOf(d Date) Period {
	back := (int(d.Time().Weekday()) + 6) % 7
	return Period{d.Add(-back), d.Add(6 - back)}
}

// Sum is a total and how many entries it adds up.
type Sum struct {
	Amount int64
	Count  int64
}

// DaySum, CategorySum and ItemSum are the rows of a [Report].
type (
	DaySum struct {
		Day             Date
		Income, Expense int64
	}
	CategorySum struct {
		Category string
		Kind     Kind
		Sum
	}
	ItemSum struct {
		Name string
		Kind Kind
		Qty  int64
		Sum
	}
)

// Report is what a ledger did in a period.
type Report struct {
	Period     Period
	Income     Sum
	Expense    Sum
	Days       []DaySum // days with entries only
	Categories []CategorySum
	Items      []ItemSum // products read from receipts and invoices
	Waiting    int64     // documents not decided yet; not in the totals
}

// Net is income minus expense.
func (r Report) Net() int64 { return r.Income.Amount - r.Expense.Amount }
