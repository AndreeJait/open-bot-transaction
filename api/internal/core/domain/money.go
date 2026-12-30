package domain

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Rupiah formats n as "Rp1.250.000".
func Rupiah(n int64) string {
	sign := ""
	if n < 0 {
		sign, n = "-", -n
	}
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return sign + "Rp" + s
}

// Words splits s into lower-case words, for keyword checks.
func Words(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		m[w] = true
	}
	return m
}

// Money is an amount found in text, and where.
type Money struct {
	Amount     int64
	Start, End int // byte offsets in the text
}

var (
	moneyRe = regexp.MustCompile(`(?i)(rp\.?\s*|idr\s*)?(\d[\d.,]*)(?:\s*(ribu|rebu|rb|k|thousand|juta|jt|million|miliar|milyar|billion)\b)?(,-)?`)
	timesRe = regexp.MustCompile(`(?i)(\d{1,4})\s*(?:x|×|\*)\s*@?\s*$`)
	atRe    = regexp.MustCompile(`(?i)\b(\d{1,4})\b[^\d]{0,40}@\s*$`)
	dateRe  = regexp.MustCompile(`\b(\d{1,2}[-/]\d{1,2}[-/]\d{2,4}|\d{4}-\d{2}-\d{2}|\d{1,2}[:.]\d{2}\s*(?:wib|wita|wit|am|pm))\b`)
)

var units = map[string]float64{"ribu": 1e3, "rebu": 1e3, "rb": 1e3, "k": 1e3, "juta": 1e6, "jt": 1e6,
	"miliar": 1e9, "milyar": 1e9, "thousand": 1e3, "million": 1e6, "billion": 1e9}

// FindMoney returns the amounts in s: "25rb", "1,5jt", "Rp 25.000", "25000",
// "2x15rb" (30.000) and "3 kopi @15rb" (45.000). Small bare numbers, like
// "2 kopi", dates and phone numbers are not money.
func FindMoney(s string) []Money {
	masked := []byte(s)
	for _, d := range dateRe.FindAllStringIndex(strings.ToLower(s), -1) {
		if d[1] <= len(masked) {
			for i := d[0]; i < d[1]; i++ {
				masked[i] = ' '
			}
		}
	}
	s = string(masked)
	var out []Money
	for _, m := range moneyRe.FindAllStringSubmatchIndex(s, -1) {
		start, end := m[0], m[1]
		group := func(i int) string {
			if m[2*i] < 0 {
				return ""
			}
			return s[m[2*i]:m[2*i+1]]
		}
		if start > 0 {
			if c := s[start-1]; c == '+' && len(group(2)) > 9 || isAlnum(c) && !timesRe.MatchString(s[:start]) || c == '#' {
				continue // part of a word, a phone number or a code
			}
		}
		prefix, digits, unit := group(1), group(2), strings.ToLower(group(3))
		trimmed := strings.TrimRight(digits, ".,")
		if unit == "" {
			end -= len(digits) - len(trimmed)
			if end < len(s) && isAlnum(s[end]) {
				continue // "3kg", "2x"
			}
		}
		n, ok := parseNumber(trimmed, unit)
		if !ok {
			continue
		}
		if prefix == "" && unit == "" && (n < 1000 || len(trimmed) == 4 && n >= 2020 && n <= 2035 || strings.HasPrefix(trimmed, "0") || len(trimmed) > 10 && !strings.ContainsAny(trimmed, ".,")) {
			continue // a quantity, a year, a phone number or an account number
		}
		if q := timesRe.FindStringSubmatchIndex(s[:start]); q != nil {
			times, _ := strconv.ParseInt(s[q[2]:q[3]], 10, 64)
			n, start = n*max(times, 1), q[0]
		} else if q := atRe.FindStringSubmatchIndex(s[:start]); q != nil {
			times, _ := strconv.ParseInt(s[q[2]:q[3]], 10, 64)
			n *= max(times, 1)
		}
		if n > 0 && n <= MaxAmount {
			out = append(out, Money{Amount: n, Start: start, End: end})
		}
	}
	return out
}

func isAlnum(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// parseNumber reads digits with Indonesian or English separators. A last
// group of three digits is thousands; with a unit, "1,5" and "1.5" are
// decimals.
func parseNumber(s, unit string) (int64, bool) {
	if len(s) > 20 {
		return 0, false
	}
	last := strings.LastIndexAny(s, ".,")
	whole, frac := s, ""
	if last >= 0 {
		tail := s[last+1:]
		if len(tail) != 3 || unit != "" && strings.Count(s, ".")+strings.Count(s, ",") == 1 && len(s[:last]) == 1 && unit != "k" && unit != "rb" && unit != "ribu" && unit != "rebu" && unit != "thousand" {
			whole, frac = s[:last], tail
			if unit == "" && len(tail) > 2 {
				return 0, false
			}
		}
	}
	whole = strings.NewReplacer(".", "", ",", "").Replace(whole)
	n, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, false
	}
	mult, ok := units[unit]
	if !ok {
		return n, true // cents are dropped: the ledger holds whole rupiah
	}
	v := float64(n) * mult
	if frac != "" {
		f, err := strconv.ParseFloat("0."+frac, 64)
		if err != nil {
			return 0, false
		}
		v += f * mult
	}
	if v > MaxAmount {
		return 0, false
	}
	return int64(v + 0.5), true
}
