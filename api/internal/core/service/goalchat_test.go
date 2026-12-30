package service

import (
	"testing"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
)

func TestParseGoal(t *testing.T) {
	const today = domain.Date("2026-12-30")
	for text, want := range map[string]NewGoal{
		"target ke jepang 25jt":                             {Name: "jepang", Target: 25_000_000},
		"target ke jepang 25jt des 2027":                    {Name: "jepang", Target: 25_000_000, Deadline: "2027-12-31"},
		"i want target go to japan 25 million by June 2027": {Name: "japan", Target: 25_000_000, Deadline: "2027-06-30"},
		"goal: Japan 25jt by 31-12-2027":                    {Name: "Japan", Target: 25_000_000, Deadline: "2027-12-31"},
		"target 25jt untuk ke Jepang sampai 15 maret 2027":  {Name: "Jepang", Target: 25_000_000, Deadline: "2027-03-15"},
		"buat target beli motor 20jt dalam 6 bulan":         {Name: "beli motor", Target: 20_000_000, Deadline: "2027-06-30"},
		"target dana darurat 10jt tahun depan":              {Name: "dana darurat", Target: 10_000_000, Deadline: "2027-12-31"},
		"target umroh 35jt 2 tahun lagi":                    {Name: "umroh", Target: 35_000_000, Deadline: "2028-12-30"},
		"target laptop 12.000.000 sebelum maret":            {Name: "laptop", Target: 12_000_000, Deadline: "2027-03-31"},
		"target nikah 50jt 2028":                            {Name: "nikah", Target: 50_000_000, Deadline: "2028-12-31"},
		"savings goal iPhone 15 20jt 2027-08-17":            {Name: "iPhone 15", Target: 20_000_000, Deadline: "2027-08-17"},
		"target 25jt":                                       {Target: 25_000_000},
	} {
		m := goalCommand.FindStringSubmatch(text)
		if m == nil {
			t.Errorf("%q is not a goal", text)
			continue
		}
		if got, _ := parseGoal(m[1], today); got != want {
			t.Errorf("%q: %+v, want %+v", text, got, want)
		}
	}
}
