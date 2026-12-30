package ocr_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/outbound/ocr"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
)

func TestRead(t *testing.T) {
	status, answer := 200, `{"provider":"BCA","amount":50000.4,"fee":2500,"total":null,"date":"2026-02-03T12:34:56","reference":" X1 ",
		"receiver":{"name":null,"account":"****123","bank":"Bank BCA"},"sender":{"name":"ANI"},"merchant":null,
		"items":[{"name":"Kopi","qty":2,"price":30000},{"name":"stray"}],"needs_review":true,"review_reasons":["provider_not_verified"]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f, _, err := r.FormFile("file")
		if err != nil || r.Header.Get("X-API-Key") != "k" {
			t.Errorf("bad request: %v", err)
			return
		}
		if b, _ := io.ReadAll(f); string(b) != "img" {
			t.Errorf("file = %q", b)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, answer)
	}))
	defer srv.Close()
	c := ocr.New(ocr.Config{URL: srv.URL, APIKey: "k"})
	r, err := c.Read(t.Context(), []byte("img"), "image/png")
	if err != nil {
		t.Fatal(err)
	}
	if *r.Amount != 50000 || *r.Fee != 2500 || r.Total != nil || r.Date != "2026-02-03" || r.Reference != "X1" || r.Receiver != "Bank BCA ****123" ||
		r.Sender != "ANI" || len(r.Items) != 1 || *r.Items[0].Qty != 2 {
		t.Fatalf("%+v", r)
	}
	for code, permanent := range map[int]bool{401: false, 500: false, 503: false, 413: true, 415: true} {
		status = code
		if _, err := c.Read(t.Context(), []byte("img"), "image/png"); err == nil || errors.Is(err, domain.ErrInvalid) != permanent {
			t.Errorf("%d: %v", code, err)
		}
	}
}
