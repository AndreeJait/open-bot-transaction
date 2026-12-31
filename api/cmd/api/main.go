// Command api runs SlipLedger: the JSON API of the web panel, the bots
// (WhatsApp, Telegram, Discord) and the document queue, in one process.
// Run one instance only: the bots and the per-chat order live in memory.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/AndreeJait/go-corekit/app"
	"github.com/AndreeJait/go-corekit/config"
	"github.com/AndreeJait/go-corekit/health"
	"github.com/AndreeJait/go-corekit/httpx"
	"github.com/AndreeJait/go-corekit/id"
	"github.com/AndreeJait/go-corekit/ratelimit"
	ratememory "github.com/AndreeJait/go-corekit/ratelimit/memory"
	"github.com/AndreeJait/go-corekit/sql/migrate"
	pg "github.com/AndreeJait/go-corekit/sql/postgres"

	"github.com/AndreeJait/open-bot-transaction/api/db"
	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/chat"
	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/chat/discord"
	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/chat/telegram"
	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/chat/waha"
	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/inbound/apierr"
	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/inbound/httpapi"
	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/inbound/worker"
	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/outbound/files"
	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/outbound/llm"
	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/outbound/ocr"
	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/outbound/password"
	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/outbound/postgres"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/service"
	"github.com/AndreeJait/open-bot-transaction/api/internal/platform"
)

// Config is read from environment variables; see .env.example.
type Config struct {
	Log      platform.Log `envPrefix:"LOG_"`
	Addr     string       `env:"HTTP_ADDR" default:":8080"`
	Postgres pg.Config    `envPrefix:"POSTGRES_"`
	// AutoMigrate applies the database migrations at start.
	AutoMigrate bool `env:"AUTO_MIGRATE" default:"true"`
	// PublicURL is the address of the web panel, like https://uang.example.com.
	PublicURL string `env:"PUBLIC_URL" default:"http://localhost:3000"`
	DataDir   string `env:"DATA_DIR" default:"./data"`
	// AdminLogin and AdminPassword make the first admin, if there is none.
	AdminLogin    string `env:"ADMIN_LOGIN"`
	AdminPassword string `env:"ADMIN_PASSWORD"`
	// TrustedProxies are the networks of the web panel and reverse proxy, so
	// the rate limit sees the visitor's address.
	TrustedProxies     []netip.Prefix `env:"TRUSTED_PROXIES"`
	RateLimitPerMinute int            `env:"RATE_LIMIT_PER_MINUTE" default:"600"`

	OCR           ocr.Config  `envPrefix:"OCR_"`
	LLM           llm.Config  `envPrefix:"LLM_"`
	WAHA          waha.Config `envPrefix:"WAHA_"`
	TelegramToken string      `env:"TELEGRAM_BOT_TOKEN"`
	DiscordToken  string      `env:"DISCORD_BOT_TOKEN"`
}

func main() {
	if err := run(context.Background()); err != nil {
		slog.Error("api stopped", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	var cfg Config
	if err := config.Load(&cfg); err != nil {
		return err
	}
	log, err := platform.NewLogger(cfg.Log)
	if err != nil {
		return err
	}
	a := app.New(app.WithLogger(log))
	public, err := url.Parse(cfg.PublicURL)
	if err != nil || public.Host == "" || cfg.RateLimitPerMinute < 1 {
		return errors.New("PUBLIC_URL must be like https://uang.example.com, and RATE_LIMIT_PER_MINUTE at least 1")
	}

	// Outbound adapters.
	pool, err := pg.Open(ctx, cfg.Postgres)
	if err != nil {
		return err
	}
	a.OnStop("postgres", func(context.Context) error { pool.Close(); return nil })
	if cfg.AutoMigrate {
		if err := migrateUp(ctx, pool); err != nil {
			return err
		}
	}
	txm := pg.NewTxManager(pool)
	store := postgres.New(txm)
	images, err := files.Open(cfg.DataDir)
	if err != nil {
		return err
	}
	reader := ocr.New(cfg.OCR)
	var interpreter service.Interpreter // stays nil without a model
	if cfg.LLM.Enabled() {
		interpreter = llm.New(cfg.LLM)
	}

	channels := httpapi.Channels{OCR: reader.Check, LLM: cfg.LLM.Enabled()}
	router := chat.Router{}
	var wa *waha.Client
	if cfg.WAHA.Enabled() {
		if err := cfg.WAHA.Validate(); err != nil {
			return err
		}
		wa = waha.New(cfg.WAHA, store, log)
		router[domain.WhatsApp], channels.WhatsApp = wa, wa
	}
	var tg *telegram.Bot
	if cfg.TelegramToken != "" {
		tg = telegram.New(cfg.TelegramToken, log)
		router[domain.Telegram], channels.Telegram = tg, tg.Status
	}
	var dc *discord.Bot
	if cfg.DiscordToken != "" {
		if dc, err = discord.New(cfg.DiscordToken, log); err != nil {
			return err
		}
		router[domain.Discord], channels.Discord = dc, dc.Status
	}

	// Core.
	env := service.Env{Now: func() time.Time { return time.Now().UTC().Truncate(time.Microsecond) }, NewID: id.New}
	accounts, err := service.NewAccounts(store, store, txm, password.New(), env)
	if err != nil {
		return err
	}
	ledger := service.NewLedger(store, store, txm, env)
	docs := service.NewDocuments(store, ledger, store, txm, images, reader, router, env, log)
	goals := service.NewGoals(store, store, txm, router, env, log)
	assistant := service.NewAssistant(accounts, store, ledger, docs, goals, router, interpreter, env, log)
	if cfg.AdminLogin != "" && cfg.AdminPassword != "" {
		made, err := accounts.Bootstrap(ctx, cfg.AdminLogin, cfg.AdminPassword)
		if err != nil {
			return fmt.Errorf("first admin: %w", err)
		}
		if made {
			log.Info("first admin created", "login", cfg.AdminLogin)
		}
	}

	// Inbound adapters.
	hc := health.New()
	hc.Add("postgres", pg.Check(pool))
	mux := http.NewServeMux()
	mux.Handle("GET /livez", hc.LiveHandler())
	mux.Handle("GET /readyz", hc.ReadyHandler())
	if wa != nil {
		wa.SetHandler(assistant.Handle)
		mux.Handle("POST /webhooks/waha", wa)
		a.OnStop("whatsapp", wa.Wait)
	}
	if tg != nil {
		tg.SetHandler(assistant.Handle)
		a.Add("telegram", tg)
	}
	if dc != nil {
		dc.SetHandler(assistant.Handle)
		a.Add("discord", dc)
	}

	rest := http.NewServeMux()
	httpapi.New(accounts, ledger, docs, goals, httpapi.Config{
		Channels:     channels,
		Logins:       ratememory.New(ratelimit.Limit{Rate: 10, Per: 10 * time.Minute, Burst: 10}),
		SecureCookie: public.Scheme == "https",
	}).Register(rest)
	csrf := http.NewCrossOriginProtection() // cookies are only good for calls from the panel itself
	if err := csrf.AddTrustedOrigin(strings.TrimRight(public.Scheme+"://"+public.Host, "/")); err != nil {
		return fmt.Errorf("PUBLIC_URL: %w", err)
	}
	csrf.SetDenyHandler(httpx.Handle(func(_ http.ResponseWriter, r *http.Request) error {
		return apierr.From(domain.Errorf(domain.ErrForbidden, "alamat panel tidak cocok dengan PUBLIC_URL"), domain.ParseLang(r.Header.Get(httpapi.LanguageHeader)))
	}))
	limit := httpx.RateLimit(ratememory.New(ratelimit.PerMinute(cfg.RateLimitPerMinute)), httpx.RateLimitBy(httpx.ClientIP(cfg.TrustedProxies...)))
	mux.Handle("/v1/", httpx.Chain(rest, limit, csrf.Handler, httpx.Timeout(50*time.Second)))

	a.Add("http", httpx.NewServer(cfg.Addr, httpx.Chain(mux, httpx.RequestID(), httpx.AccessLog(log), httpx.Recover(log), httpx.SecureHeaders())))
	a.Add("documents", worker.Documents(docs, log))
	a.Add("alerts", worker.Alerts(goals, log))
	a.Add("cleanup", worker.CleanUp(accounts, log))
	log.Info("api starting", "addr", cfg.Addr, "whatsapp", wa != nil, "telegram", tg != nil, "discord", dc != nil, "llm", interpreter != nil)
	return a.Run(ctx)
}

func migrateUp(ctx context.Context, pool *pgxpool.Pool) error {
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()
	m, err := migrate.New(sqlDB, migrate.Postgres, db.Migrations, migrate.WithDir("migrations"))
	if err != nil {
		return err
	}
	return m.Up(ctx)
}
