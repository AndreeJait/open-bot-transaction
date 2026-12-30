package telegram

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/service"
)

func TestBot(t *testing.T) {
	var mu sync.Mutex
	calls := map[string]string{}
	served := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		defer mu.Unlock()
		method := strings.TrimPrefix(r.URL.Path, "/botTOKEN/")
		calls[method] = string(b)
		switch method {
		case "getUpdates":
			if served {
				_, _ = io.WriteString(w, `{"ok":true,"result":[]}`)
				return
			}
			served = true
			_, _ = io.WriteString(w, `{"ok":true,"result":[
			 {"update_id":1,"message":{"message_id":1,"from":{"id":77,"username":"Budi","first_name":"Budi"},"chat":{"id":77,"type":"private"},"text":"halo"}},
			 {"update_id":2,"message":{"message_id":2,"from":{"id":77},"chat":{"id":77,"type":"private"},"caption":"masuk","photo":[{"file_id":"s","file_size":10},{"file_id":"big","file_size":99}]}},
			 {"update_id":3,"message":{"message_id":3,"from":{"id":77},"chat":{"id":-5,"type":"group"},"text":"group"}},
			 {"update_id":4,"callback_query":{"id":"q","from":{"id":77},"data":"doc|x|income","message":{"message_id":9,"chat":{"id":77,"type":"private"}}}}]}`)
		case "getFile":
			_, _ = io.WriteString(w, `{"ok":true,"result":{"file_path":"photos/1.jpg"}}`)
		case "/file/botTOKEN/photos/1.jpg":
			_, _ = io.WriteString(w, "JPEG")
		case "sendMessage":
			_, _ = io.WriteString(w, `{"ok":false,"description":"chat not found"}`)
		default:
			_, _ = io.WriteString(w, `{"ok":true,"result":true}`)
		}
	}))
	defer srv.Close()
	b := New("TOKEN", slog.New(slog.DiscardHandler))
	b.base = srv.URL
	var got []service.Inbound
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	b.SetHandler(func(_ context.Context, in service.Inbound) error {
		if got = append(got, in); len(got) == 3 {
			cancel()
		}
		return nil
	})
	if err := b.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].Text != "halo" || got[0].SenderID != "77" || got[0].Username != "Budi" || got[1].Text != "masuk" || got[2].Button != "doc|x|income" {
		t.Fatalf("%+v", got)
	}
	data, err := got[1].Image(t.Context())
	if err != nil || string(data) != "JPEG" || !strings.Contains(calls["getFile"], "big") {
		t.Fatalf("%q %v %s", data, err, calls["getFile"])
	}
	err = b.Send(t.Context(), "77", service.Message{Text: "Hai", Hint: "Balas 1", Buttons: [][]service.Button{{{Label: "Ya", Data: "y"}}}})
	if err == nil || !strings.Contains(calls["sendMessage"], `"callback_data":"y"`) || strings.Contains(calls["sendMessage"], "Balas 1") {
		t.Fatalf("%v %s", err, calls["sendMessage"])
	}
}

func TestTokenStaysOutOfErrors(t *testing.T) {
	b := New("SECRET", slog.New(slog.DiscardHandler))
	b.base = "http://127.0.0.1:1"
	if err := b.call(t.Context(), "getMe", nil, nil); err == nil || strings.Contains(err.Error(), "SECRET") {
		t.Fatal(err)
	}
	if b.safe(errors.New("x")).Error() != "x" {
		t.Fatal("changed another error")
	}
}
