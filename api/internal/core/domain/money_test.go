package domain_test

import (
	"testing"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
)

func TestFindMoney(t *testing.T) {
	for in, want := range map[string][]int64{
		"beli kopi 25rb":                    {25000},
		"kopi 25k":                          {25000},
		"kopi 25 ribu":                      {25000},
		"gaji 5 juta":                       {5000000},
		"gaji 5,5jt":                        {5500000},
		"jual motor 1.250jt":                {1250000}, // 1,25 juta
		"makan Rp 25.000":                   {25000},
		"makan Rp25.000,00":                 {25000},
		"makan 25.000,-":                    {25000},
		"invoice 1,250,000.50":              {1250000},
		"bayar 25000.":                      {25000},
		"2 kopi 30rb":                       {30000},
		"kopi 2x15rb":                       {30000},
		"kopi 2 x @15.000":                  {30000},
		"3 kopi @15rb":                      {45000},
		"kopi 25rb dan roti 10rb":           {25000, 10000},
		"beras 5kg 70rb":                    {70000},
		"telepon 081234567890":              nil,
		"wa +6281234567890":                 nil,
		"2 kopi":                            nil,
		"tanggal 30-12-2026 bayar 50rb":     {50000},
		"rekening 1234567890123 kirim 10rb": {10000},
		"Rp500":                             {500},
		"gaji desember 2026 5jt":            {5000000},
		"parkir 2000":                       {2000},
		"lari 5 m":                          nil,
		"halo":                              nil,
		"sewa ruko 1,2 miliar":              {1200000000},
		"kode K7Q2":                         nil,
		"rumah 999999999999999 juta":        nil,
	} {
		got := domain.FindMoney(in)
		ok := len(got) == len(want)
		for i := 0; ok && i < len(want); i++ {
			ok = got[i].Amount == want[i]
		}
		if !ok {
			t.Errorf("%q: got %+v, want %v", in, got, want)
		}
	}
}

func TestRupiah(t *testing.T) {
	for n, want := range map[int64]string{0: "Rp0", 500: "Rp500", 25000: "Rp25.000", 1250000: "Rp1.250.000", -1000: "-Rp1.000"} {
		if got := domain.Rupiah(n); got != want {
			t.Errorf("%d: %s, want %s", n, got, want)
		}
	}
}

func TestNormalizePhone(t *testing.T) {
	for in, want := range map[string]string{"0812-3456-7890": "6281234567890", "+62 812 3456 7890": "6281234567890",
		"6281234567890": "6281234567890", "81234567890": "6281234567890", "+14155550123": "14155550123", "abc": "", "123": ""} {
		if got, _ := domain.NormalizePhone(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func p(n int64) *int64 { return &n }

// The payer pays the bank's fee; the receiver never gets it.
func TestAmountFor(t *testing.T) {
	for _, c := range []struct {
		r               domain.Reading
		income, expense int64
	}{
		{domain.Reading{Amount: p(50000), Fee: p(2500), Total: p(52500)}, 50000, 52500},
		{domain.Reading{Fee: p(2500), Total: p(52500)}, 50000, 52500},
		{domain.Reading{Amount: p(50000), Fee: p(2500)}, 50000, 52500},
		{domain.Reading{Total: p(80000)}, 80000, 80000},
		{domain.Reading{}, 0, 0},
	} {
		if i, e := c.r.AmountFor(domain.Income), c.r.AmountFor(domain.Expense); i != c.income || e != c.expense {
			t.Errorf("%+v: income %d expense %d, want %d %d", c.r, i, e, c.income, c.expense)
		}
	}
}

func TestPeriods(t *testing.T) {
	if got := domain.WeekOf("2026-12-30"); got != (domain.Period{From: "2026-12-28", To: "2027-01-03"}) {
		t.Errorf("week = %v", got)
	}
	if got := domain.MonthOf("2028-02-10"); got != (domain.Period{From: "2028-02-01", To: "2028-02-29"}) {
		t.Errorf("month = %v", got)
	}
}

func TestSaneDate(t *testing.T) {
	for in, want := range map[domain.Date]domain.Date{"": "2026-12-30", "2026-12-29": "2026-12-29", "2027-05-01": "2026-12-30", "2020-01-01": "2026-12-30"} {
		if got := (domain.Reading{Date: in}).SaneDate("2026-12-30"); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
