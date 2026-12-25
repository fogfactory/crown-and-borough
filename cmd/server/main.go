package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	// The IANA zone database travels with the binary: a rhythm names its time
	// zone, and the runtime image may carry none.
	_ "time/tzdata"

	"github.com/fogfactory/crown-and-borough/internal/api"
	"github.com/fogfactory/crown-and-borough/internal/auth"
	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	codexmcp "github.com/fogfactory/crown-and-borough/internal/mcp"
	"github.com/fogfactory/crown-and-borough/internal/notify"
	"github.com/fogfactory/crown-and-borough/internal/store"
	firestorestore "github.com/fogfactory/crown-and-borough/internal/store/firestore"
	webassets "github.com/fogfactory/crown-and-borough/web"
)

const (
	defaultSeed    = "crown-and-borough-dev"
	defaultPlayers = 4
)

var version = "dev"

// hotseatHost is the development actor that owns the local hotseat game. It
// is also the actor used when a development request names no player.
const hotseatHost = "P1"

func main() {
	assetsDir := os.Getenv("ASSETS_DIR")
	if assetsDir == "" {
		assetsDir = "assets"
	}
	assets, err := assetgen.Load(assetsDir)
	if err != nil {
		log.Fatalf("failed to load assets: %v", err)
	}
	balance, err := assetgen.LoadBalance(assetsDir)
	if err != nil {
		log.Fatalf("failed to load balance: %v", err)
	}
	rules, err := assetgen.LoadRules(assetsDir, balance)
	if err != nil {
		log.Fatalf("failed to load player rules: %v", err)
	}
	codex, err := assetgen.LoadCodex(assetsDir, balance)
	if err != nil {
		log.Fatalf("failed to load codex: %v", err)
	}
	log.Printf("assets loaded from %s: %d communes, %d prenoms", assetsDir, len(assets.Communes), len(assets.Prenoms))

	onlineDevMode := os.Getenv("ONLINE_DEV_MODE") == "true"
	publicAppURL := strings.TrimSpace(os.Getenv("PUBLIC_APP_URL"))
	if !onlineDevMode && publicAppURL == "" {
		log.Fatal("PUBLIC_APP_URL is required outside ONLINE_DEV_MODE")
	}
	gameStore, closeGameStore, storeErr := newGameStore(context.Background(), balance, assets, onlineDevMode)
	if storeErr != nil {
		log.Fatalf("failed to initialize game store: %v", storeErr)
	}
	defer closeGameStore()
	if memory, ok := gameStore.(*store.MemoryStore); ok {
		if err := createHotseatGame(context.Background(), memory); err != nil {
			log.Fatalf("failed to create default game: %v", err)
		}
		applyDemoScenario(memory)
	}
	if persistent, ok := gameStore.(*firestorestore.FirestoreStore); ok {
		if _, restoreErr := persistent.Restore(context.Background()); restoreErr != nil {
			log.Fatalf("failed to restore Firestore games: %v", restoreErr)
		}
	}
	readinessChecks := make([]api.ReadinessCheck, 0, 2)
	if persistent, ok := gameStore.(*firestorestore.FirestoreStore); ok {
		readinessChecks = append(readinessChecks, persistent.Ready)
	}

	options := serverOptions{
		Rules:            rules,
		Codex:            codex,
		Balance:          balance,
		Store:            gameStore,
		Development:      onlineDevMode,
		CreatorGate:      creatorGateForEnvironment(onlineDevMode),
		Readiness:        readinessChecks,
		SeedAssets:       &assets,
		BugIssues:        bugIssueClient(),
		BugWebhookSecret: os.Getenv("GITHUB_BUG_WEBHOOK_SECRET"),
	}
	if !onlineDevMode {
		projectID := os.Getenv("FIREBASE_PROJECT_ID")
		if projectID == "" {
			projectID = os.Getenv("GOOGLE_CLOUD_PROJECT")
		}
		verifier, verifierErr := auth.NewFirebaseVerifierWithOptions(context.Background(), projectID, auth.FirebaseVerifierOptions{CheckRevoked: true})
		if verifierErr != nil {
			log.Fatalf("failed to initialize Firebase Auth: %v", verifierErr)
		}
		options.Actor = api.FirebaseActorResolver(verifier)
		options.Readiness = append(options.Readiness, verifier.Ready)
	}
	// The turns whose deadline passed are resolved while the process lives; the
	// requests cover an instance that was scaled down in between.
	sweepContext, stopSweeping := context.WithCancel(context.Background())
	defer stopSweeping()
	options.SweepContext = sweepContext
	server := newApplicationServer(options)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port
	log.Printf("starting server on %s", addr)
	rateLimit := rateLimitFromEnv()
	if rateLimit.Requests > 0 {
		log.Printf("rate limit: %d requests per %s per client and route class, %d trusted proxy hops", rateLimit.Requests, rateLimit.Window, rateLimit.TrustedProxyHops)
	} else {
		log.Print("rate limit: disabled")
	}
	httpServer := newHTTPServer(addr, httpHandler(server, rateLimit, onlineDevMode))
	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

// HTTP server timeouts. They bound how long a slow or stalled client can keep
// a connection (and a Cloud Run concurrency slot) busy; request bodies are
// additionally capped by http.MaxBytesReader in the handlers.
const (
	readHeaderTimeout = 10 * time.Second
	readTimeout       = 30 * time.Second
	writeTimeout      = 60 * time.Second
	idleTimeout       = 120 * time.Second
	maxHeaderBytes    = 32 << 10
)

// httpHandler wraps the application with its cross-cutting middleware. The
// security headers are outermost so that every response carries them, errors
// and preflights included; CORS wraps the limiter so that a 429 stays readable
// cross-origin and preflight requests never draw from a bucket. HSTS and the
// strict Content Security Policy apply to production only, not to the
// development mode or the local Firebase emulators.
func httpHandler(server http.Handler, rateLimit api.RateLimitConfig, development bool) http.Handler {
	return api.WithSecurityHeaders(api.WithCORSMode(api.WithRateLimit(server, rateLimit), development), api.IsProduction(development))
}

func newHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
	}
}

// rateLimitFromEnv reads RATE_LIMIT_REQUESTS (default 120, 0 disables),
// RATE_LIMIT_WINDOW (Go duration, default 1m) and TRUSTED_PROXY_HOPS (default
// 1 on Cloud Run, where K_SERVICE is set, else 0).
func rateLimitFromEnv() api.RateLimitConfig {
	cfg := api.RateLimitConfig{Requests: 120, Window: time.Minute}
	if os.Getenv("K_SERVICE") != "" {
		cfg.TrustedProxyHops = 1
	}
	if v, ok := envCount("RATE_LIMIT_REQUESTS"); ok {
		cfg.Requests = v
	}
	if v, ok := envCount("TRUSTED_PROXY_HOPS"); ok {
		cfg.TrustedProxyHops = v
	}
	if raw := strings.TrimSpace(os.Getenv("RATE_LIMIT_WINDOW")); raw != "" {
		if v, err := time.ParseDuration(raw); err == nil && v > 0 {
			cfg.Window = v
		} else {
			log.Printf("RATE_LIMIT_WINDOW=%q ignored: want a positive duration such as 1m", raw)
		}
	}
	return cfg
}

// envCount reads a non-negative integer variable and warns about any other
// value, so a typo does not silently leave a default in force.
func envCount(name string) (int, bool) {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return 0, false
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 {
		log.Printf("%s=%q ignored: want a non-negative integer", name, raw)
		return 0, false
	}
	return value, true
}

// bugRepository receives the bug report issues.
const bugRepository = "fogfactory/crown-and-borough"

// bugIssueClient authenticates as the GitHub App described by
// GITHUB_BUG_APP_ID, GITHUB_BUG_APP_INSTALLATION_ID and
// GITHUB_BUG_APP_PRIVATE_KEY, or else with the GITHUB_BUG_TOKEN bot token
// (local development). Without either the route is disabled.
func bugIssueClient() api.IssueCreator {
	app, err := api.NewGitHubAppIssueClient(
		os.Getenv("GITHUB_BUG_APP_ID"),
		os.Getenv("GITHUB_BUG_APP_INSTALLATION_ID"),
		os.Getenv("GITHUB_BUG_APP_PRIVATE_KEY"),
		bugRepository,
	)
	if err != nil {
		log.Printf("bug reports: GitHub App disabled: %v", err)
	}
	if app != nil {
		return app
	}
	if token := api.NewGitHubIssueClient(os.Getenv("GITHUB_BUG_TOKEN"), bugRepository); token != nil {
		return token
	}
	return nil
}

func newGameStore(ctx context.Context, balance assetgen.Balance, assets assetgen.Assets, onlineDevMode bool) (store.GameStore, func(), error) {
	if onlineDevMode && strings.TrimSpace(os.Getenv("FIRESTORE_EMULATOR_HOST")) == "" {
		return store.NewMemoryStoreWithOptions(balance, assets, store.MemoryStoreOptions{
			PrivacyTracker:   api.TrackTurnPrivacy,
			StrictMembership: false,
		}), func() {}, nil
	}
	persistent, err := firestorestore.NewFromEnv(ctx, balance, assets, firestorestore.Options{
		PrivacyTracker:   api.TrackTurnPrivacy,
		StrictMembership: !onlineDevMode,
	})
	if err != nil {
		return nil, nil, err
	}
	return persistent, func() { _ = persistent.Close() }, nil
}

// createHotseatGame creates the local hotseat game described by SEED and
// PLAYERS, owned by hotseatHost, so the hotseat frontend opens on a game.
func createHotseatGame(ctx context.Context, gameStore store.GameStore) error {
	seed := os.Getenv("SEED")
	if seed == "" {
		seed = defaultSeed
	}
	playerCount, err := parsePlayerCount(os.Getenv("PLAYERS"), defaultPlayers)
	if err != nil {
		return fmt.Errorf("parse PLAYERS: %w", err)
	}
	players := make([]engine.PlayerInit, playerCount)
	for index := range players {
		players[index] = engine.PlayerInit{Name: fmt.Sprintf("P%d", index+1)}
	}
	_, err = gameStore.Create(ctx, store.Actor{ID: hotseatHost, Development: true}, store.CreateRequest{
		Name:    "Hotseat",
		Seed:    seed,
		Players: players,
	})
	return err
}

func parsePlayerCount(value string, fallback int) (int, error) {
	if value == "" {
		return fallback, nil
	}
	count, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("players must be an integer: %w", err)
	}
	return count, nil
}

// serverOptions configures the application server. Development trusts the
// ?player= query and X-Dev-Player header (ONLINE_DEV_MODE); otherwise Actor
// must authenticate requests.
type serverOptions struct {
	Rules       assetgen.Rules
	Codex       assetgen.Codex
	Balance     assetgen.Balance
	Store       store.GameStore
	Development bool
	Actor       api.ActorResolver
	CreatorGate api.CreatorGate
	Readiness   []api.ReadinessCheck
	SeedAssets  *assetgen.Assets
	// BugIssues files the issues of POST /api/bugs; nil disables the route.
	BugIssues api.IssueCreator
	// BugWebhookSecret signs the GitHub webhook that deletes the report of a
	// closed bug issue; empty leaves POST /api/github/webhook off.
	BugWebhookSecret string
	// SweepContext, when set, starts the resolution of the due turns (once,
	// then on a ticker) until it is cancelled; the tests leave it nil.
	SweepContext context.Context
}

func newApplicationServer(options serverOptions) *http.ServeMux {
	resolveActor := options.Actor
	if resolveActor == nil {
		if options.Development {
			resolveActor = api.DevActorResolver(hotseatHost)
		} else {
			resolveActor = api.BearerActorResolver(func(string) (store.Actor, error) {
				return store.Actor{}, api.ErrUnauthorized
			})
		}
	}

	// Email notifications and the activity they rely on are online only, like
	// the chat: hotseat has no accounts to write to.
	var notifier api.Notifier
	// The Discord webhook of a game is a second delivery channel of the same
	// events; online only, like the emails, but independent of them.
	var discord *notify.DiscordService
	if webhooks, ok := options.Store.(store.DiscordWebhookStore); ok && !options.Development {
		discord = notify.NewDiscordService(webhooks, notify.NewDiscordClientWithTransport(discordTransport()), os.Getenv("PUBLIC_APP_URL"))
	} else if !options.Development {
		log.Print("discord webhooks: disabled, the store keeps no webhooks")
	}
	if state, ok := options.Store.(store.NotificationStateStore); ok && !options.Development {
		mailer, mailerErr := notify.NewMailerFromEnv(os.Getenv)
		if mailerErr != nil {
			log.Fatalf("failed to configure email notifications: %v", mailerErr)
		}
		if _, silent := mailer.(notify.LogMailer); silent {
			log.Print("email notifications: SMTP_HOST or SMTP_FROM is empty, emails are logged and skipped")
		}
		if profileReader, ok := options.Store.(notify.ProfileReader); ok {
			mailNotifier := notify.NewNotifier(mailer, profileReader, state, os.Getenv("PUBLIC_APP_URL"))
			mailNotifier.SetBalance(options.Balance)
			if discord != nil {
				mailNotifier.SetDiscord(discord)
			}
			notifier = mailNotifier
		} else {
			log.Print("email notifications: disabled, the store has no player profiles")
		}
		resolveActor = api.WithActivity(resolveActor, notify.NewActivityTracker(state))
	}
	// Without the email notifier, the announcements still need a notifier.
	if notifier == nil && discord != nil {
		notifier = notify.NewDiscordNotifier(discord)
	}

	mux := http.NewServeMux()
	mountVersion(mux)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.Handle("GET /api/rules", api.RulesHandler(options.Rules))
	mux.Handle("/api/codex/", api.CodexHandler(options.Codex, options.Rules))
	// The codex for AI assistants: read-only, public, no game data.
	mux.Handle("/mcp", codexmcp.NewHandler(options.Codex, options.Rules))
	profiles, _ := options.Store.(store.ProfileStore)
	// The chat is online only: hotseat has no accounts to sign messages for.
	var chat *store.ChatService
	if backend, ok := options.Store.(store.ChatBackend); ok && !options.Development {
		chat = store.NewChatService(options.Store, backend)
	}
	games := api.NewGamesHandlerWithOptions(options.Store, options.Rules, api.GamesHandlerOptions{
		Actor:            resolveActor,
		Balance:          options.Balance,
		Profiles:         profiles,
		RequireProfile:   !options.Development,
		StrictMembership: !options.Development,
		InviteBaseURL:    os.Getenv("PUBLIC_APP_URL"),
		CreatorGate:      options.CreatorGate,
		Chat:             chat,
		Notifier:         notifier,
		Discord:          discord,
	})
	if options.SweepContext != nil {
		go games.RunSweeper(options.SweepContext)
	}
	// The hotseat client does not declare a build: only the hosted server checks it.
	var gamesRoute http.Handler = games
	if !options.Development {
		gamesRoute = api.RequireClientVersion(applicationVersion(), games)
	}
	mux.Handle("/api/games", gamesRoute)
	mux.Handle("/api/games/", gamesRoute)
	// The admin repair interface answers 404 to anyone but an administrator and
	// is not behind the games API's client version gate.
	mux.Handle("/api/admin/", api.NewAdminHandler(options.Store, resolveActor))
	mux.Handle("/api/auth/", api.NewAuthHandler(profiles, resolveActor))
	// Firestore keeps bug reports in their own collection; without it the
	// handler keeps them in memory.
	bugReports, _ := options.Store.(store.BugReportStore)
	if bugReports == nil {
		bugReports = store.NewMemoryBugReportStore()
	}
	mux.Handle("/api/bugs", api.NewBugsHandler(api.BugHandlerOptions{Actor: resolveActor, Issues: options.BugIssues, State: games.PlayerState, Reports: bugReports}))
	// GitHub tells the server when a bug issue is closed, to purge its report.
	if webhook := api.NewBugWebhookHandler(options.BugWebhookSecret, bugRepository, bugReports); webhook != nil {
		mux.Handle("/api/github/webhook", webhook)
	}
	if options.SeedAssets != nil {
		mux.Handle("GET /api/seed", api.SeedHandler(*options.SeedAssets))
	}
	if len(options.Readiness) > 0 {
		mux.HandleFunc("GET /healthz/ready", api.ReadinessHandler(options.Readiness...))
	}
	if demoMountForge != nil {
		demoMountForge(mux, options.Store)
	}
	mountFrontend(mux)
	return mux
}

func mountFrontend(mux *http.ServeMux) {
	// The same binary serves the SPA in hotseat, emulator, and hosted modes.
	mux.Handle("/", webassets.NewEmbeddedHandler())
}

func mountVersion(mux *http.ServeMux) {
	mux.Handle("GET /api/version", api.VersionHandler(applicationVersion()))
}

func applicationVersion() string {
	if value := strings.TrimSpace(version); value != "" && value != "dev" {
		return value
	}
	if value := strings.TrimSpace(os.Getenv("APP_VERSION")); value != "" {
		return value
	}
	return "dev"
}
