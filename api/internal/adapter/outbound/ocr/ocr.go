// Package ocr reads slips with the transaction OCR service
// (github.com/AndreeJait/ocr-for-transaction).
package ocr

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"time"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
)

// Config says where the service is.
type Config struct {
	URL     string        `env:"URL" default:"http://transaction-ocr:8000"`
	APIKey  string        `env:"API_KEY"`
	Timeout time.Duration `env:"TIMEOUT" default:"60s"`
}

// Client is a service.SlipReader.
type Client struct {
	cfg  Config
	http *http.Client
}

// New returns a client. The document queue retries, so the client does not.
func New(cfg Config) *Client {
	cfg.URL = strings.TrimRight(cfg.URL, "/")
	return &Client{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout}}
}

type party struct {
	Name    *string `json:"name"`
	Account *string `json:"account"`
	Bank    *string `json:"bank"`
}

type response struct {
	Provider      *string  `json:"provider"`
	Amount        *float64 `json:"amount"`
	Fee           *float64 `json:"fee"`
	Total         *float64 `json:"total"`
	Date          *string  `json:"date"`
	Reference     *string  `json:"reference"`
	Receiver      party    `json:"receiver"`
	Sender        party    `json:"sender"`
	Merchant      *string  `json:"merchant"`
	Items         []item   `json:"items"`
	NeedsReview   bool     `json:"needs_review"`
	ReviewReasons []string `json:"review_reasons"`
}

type item struct {
	Name  *string  `json:"name"`
	Qty   *float64 `json:"qty"`
	Price *float64 `json:"price"`
}

// Read implements service.SlipReader.
func (c *Client) Read(ctx context.Context, image []byte, mime string) (domain.Reading, error) {
	var none domain.Reading
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreatePart(textproto.MIMEHeader{
		"Content-Disposition": {`form-data; name="file"; filename="slip"`}, "Content-Type": {mime}})
	if err != nil {
		return none, err
	}
	_, _ = part.Write(image)
	if err := form.Close(); err != nil {
		return none, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.URL+"/extract", &body)
	if err != nil {
		return none, err
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	if c.cfg.APIKey != "" {
		req.Header.Set("X-API-Key", c.cfg.APIKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return none, fmt.Errorf("ocr: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return none, fmt.Errorf("ocr: %w", err)
	}
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType, http.StatusUnprocessableEntity:
		return none, domain.Errorf(domain.ErrInvalid, "gambar ditolak layanan OCR (%d)", resp.StatusCode)
	default: // 401 too: a wrong key is ours to fix, then the queue goes on
		return none, fmt.Errorf("ocr: status %d", resp.StatusCode)
	}
	var r response
	if err := json.Unmarshal(raw, &r); err != nil {
		return none, fmt.Errorf("ocr: decode: %w", err)
	}
	return toReading(r, raw), nil
}

// Check reports whether the service is up.
func (c *Client) Check(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.cfg.URL+"/health", nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ocr: status %d", resp.StatusCode)
	}
	return nil
}

func toReading(r response, raw []byte) domain.Reading {
	out := domain.Reading{Provider: text(r.Provider), Merchant: text(r.Merchant), Reference: text(r.Reference), Sender: who(r.Sender),
		Receiver: who(r.Receiver), Amount: rupiah(r.Amount), Fee: rupiah(r.Fee), Total: rupiah(r.Total), NeedsReview: r.NeedsReview,
		ReviewReasons: r.ReviewReasons, Raw: raw}
	if d := text(r.Date); len(d) >= 10 {
		if date, err := domain.ParseDate(d[:10]); err == nil {
			out.Date = date
		}
	}
	for _, it := range r.Items {
		// A name alone is usually a stray word, not a product.
		if name := text(it.Name); name != "" && (it.Qty != nil || it.Price != nil) {
			out.Items = append(out.Items, domain.Item{Name: name, Qty: whole(it.Qty, 1_000_000), Price: rupiah(it.Price)})
		}
	}
	return out
}

func text(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(strings.ReplaceAll(*p, "\x00", ""))
}

// who is the name, or the account if no name is printed.
func who(p party) string {
	if n := text(p.Name); n != "" {
		return n
	}
	return strings.TrimSpace(text(p.Bank) + " " + text(p.Account))
}

func whole(p *float64, limit float64) *int64 {
	if p == nil || math.IsNaN(*p) || *p < 0 || *p > limit {
		return nil
	}
	n := int64(math.Round(*p))
	return &n
}

func rupiah(p *float64) *int64 { return whole(p, domain.MaxAmount) }
