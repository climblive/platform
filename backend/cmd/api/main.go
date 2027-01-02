package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"embed"
	"encoding/base64"
	"fmt"
	"io/fs"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"os/user"
	"strconv"
	"strings"

	"sync"
	"syscall"
	"time"

	"uuid"

	_ "github.com/climblive/platform/backend/cmd/api/migrations"
	"github.com/climblive/platform/backend/internal/authorizer"
	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/emaildelivery"
	"github.com/climblive/platform/backend/internal/emailotp"
	"github.com/climblive/platform/backend/internal/events"
	"github.com/climblive/platform/backend/internal/grantjwt"
	"github.com/climblive/platform/backend/internal/grants"
	"github.com/climblive/platform/backend/internal/handlers/rest"
	"github.com/climblive/platform/backend/internal/repository"
	"github.com/climblive/platform/backend/internal/roles"
	"github.com/climblive/platform/backend/internal/scores"
	"github.com/climblive/platform/backend/internal/scrubber"
	"github.com/climblive/platform/backend/internal/sessions"
	"github.com/climblive/platform/backend/internal/smtpdelivery"
	"github.com/climblive/platform/backend/internal/usecases"
	"github.com/climblive/platform/backend/internal/utils"
	"github.com/go-errors/errors"
	"github.com/lmittmann/tint"
	"github.com/mattn/go-isatty"

	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

//go:embed all:web
var webAssets embed.FS

const defaultScoreEngineMaxLifetime = 24 * time.Hour
const httpReadHeaderTimeout = 10 * time.Second
const httpReadTimeout = 30 * time.Second
const httpWriteTimeout = 30 * time.Second
const httpIdleTimeout = 2 * time.Minute

const appCSP = "default-src 'self'; connect-src 'self' *.fontawesome.com *.sentry.io data:; style-src 'self' https://fonts.googleapis.com 'unsafe-inline'; font-src 'self' https://fonts.gstatic.com; object-src 'none'; frame-ancestors %s; form-action 'none'; base-uri 'self'; img-src 'self' data:; report-uri https://o4509937603641344.ingest.de.sentry.io/api/4509937616093264/security/?sentry_key=019099d850441f60cea5d465e217f768"

const wwwCSP = "default-src 'self'; connect-src 'self' https://climblive.app https://labs.climblive.app; script-src 'self' 'sha256-jIhoHP5AYEa/rjrf399lCKS/+7hIAc+G1cKDLBSPd7o='; style-src 'self' https://fonts.googleapis.com 'unsafe-inline'; font-src 'self' https://fonts.gstatic.com; frame-ancestors 'none'; form-action 'none'; base-uri 'self'"

type registrationCodeGenerator struct {
}

func (g *registrationCodeGenerator) Generate(length int) string {
	code := make([]byte, 0, length)
	for len(code) < length {
		var random [32]byte
		_, _ = rand.Read(random[:])
		for _, value := range random {
			if value < 250 && len(code) < length {
				code = append(code, '0'+value%10)
			}
		}
	}
	return string(code)
}

type uuidGenerator struct {
}

func (g *uuidGenerator) Generate() uuid.UUID {
	return uuid.New()
}

func HandleCORSPreFlight(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, PUT, DELETE, PATCH")
	w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
	w.WriteHeader(http.StatusOK)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	w := os.Stdout

	logger := slog.New(tint.NewTextHandler(w, nil))

	slog.SetDefault(slog.New(
		tint.NewTextHandler(
			w,
			&tint.Options{
				Level:       slog.LevelDebug,
				TimeFormat:  time.Kitchen,
				NoColor:     !isatty.IsTerminal(w.Fd()),
				AddSource:   false,
				ReplaceAttr: nil,
			},
		),
	))

	slog.SetDefault(logger)
	smtpProvider, err := smtpdelivery.FromEnvironment()
	if err != nil {
		panic(err)
	}
	if smtpProvider == nil {
		panic("SMTP delivery is required for email authentication")
	}
	otpHasher, err := emailotp.New(os.Getenv("OTP_HASH_KEY"))
	if err != nil {
		panic(err)
	}
	otpKey, _ := base64.StdEncoding.DecodeString(os.Getenv("OTP_HASH_KEY"))
	grantKey, _ := base64.StdEncoding.DecodeString(os.Getenv("GRANT_SIGNING_KEY"))
	if bytes.Equal(otpKey, grantKey) {
		panic("OTP_HASH_KEY must be separate from GRANT_SIGNING_KEY")
	}

	noTLS := os.Getenv("NO_TLS") == "true"
	if noTLS {
		slog.Warn("running in insecure mode", "tls", "off")
	}

	var (
		listenPort int
		tlsConfig  *tls.Config
	)
	if noTLS {
		listenPort = 8090
	} else {
		tlsConfig = loadTLSConfig()
		listenPort = 443
	}

	var barriers []*sync.WaitGroup

	dbPort, _ := strconv.Atoi(os.Getenv("DB_PORT"))

	database, err := repository.NewDatabase(
		os.Getenv("DB_USERNAME"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		dbPort,
		os.Getenv("DB_DATABASE"))
	if err != nil {
		if stack := utils.GetErrorStack(err); stack != "" {
			log.Println(stack)
		}

		panic(err)
	}

	goose.SetBaseFS(embedMigrations)

	if err := goose.SetDialect("mysql"); err != nil {
		panic(err)
	}

	if err := goose.Up(database.Handle, "migrations"); err != nil {
		panic(err)
	}

	scoreEngineMaxLifetime := getScoreEngineMaxLifetime()
	slog.Info("score engine maximum lifetime cap enabled", "max_lifetime", scoreEngineMaxLifetime)

	sessionService := &sessions.Service{Repo: database}
	authorizer := authorizer.NewAuthorizer(database, sessionService)
	eventBroker := events.NewBroker()
	resultKeeper := scores.NewResultKeeper(eventBroker, database)
	pointValueKeeper := scores.NewPointValueKeeper(eventBroker, scoreEngineMaxLifetime+time.Hour)
	scoreEngineStoreHydrator := &scores.StandardEngineStoreHydrator{Repo: database}

	scoreEngineManager := scores.NewScoreEngineManager(
		database,
		scoreEngineStoreHydrator,
		eventBroker,
		scoreEngineMaxLifetime,
	)

	competitorUseCase := usecases.CompetitorUseCase{
		Repo:             database,
		Authorizer:       authorizer,
		EventBroker:      eventBroker,
		ResultKeeper:     resultKeeper,
		PointValueKeeper: pointValueKeeper,
	}

	scrubInterval := time.Hour
	scrubberRunner := scrubber.New(&competitorUseCase, scrubInterval)

	barriers = append(barriers,
		resultKeeper.Run(ctx, scores.WithPanicRecovery()),
		scoreEngineManager.Run(ctx, scores.WithPanicRecovery()),
		scrubberRunner.Run(ctx, scrubber.WithPanicRecovery()),
		pointValueKeeper.Run(ctx, scores.WithPanicRecovery()))

	apiMux := setupMux(
		database,
		authorizer,
		eventBroker,
		resultKeeper,
		&scoreEngineManager,
		scrubberRunner,
		pointValueKeeper,
		sessionService,
		smtpProvider,
		otpHasher,
	)

	appMux := http.NewServeMux()
	appMux.Handle("/api/", http.StripPrefix("/api", noCacheHandler(apiMux)))
	appMux.Handle("/admin/api/", sessions.AdminScope(http.StripPrefix("/admin/api", noCacheHandler(apiMux))))
	installAppStaticHandlers(appMux)

	wwwMux := http.NewServeMux()
	installWWWStaticHandlers(wwwMux)

	wwwHost := os.Getenv("WWW_HOST")

	httpServer := &http.Server{
		Addr: net.JoinHostPort("0.0.0.0", strconv.Itoa(listenPort)),
		Handler: securityHeaders(&httpRouter{
			appHandler: accessLog(appMux),
			wwwHandler: wwwMux,
			wwwHost:    wwwHost,
		}),
		DisableGeneralOptionsHandler: false,
		TLSConfig:                    tlsConfig,
		ReadTimeout:                  httpReadTimeout,
		ReadHeaderTimeout:            httpReadHeaderTimeout,
		WriteTimeout:                 httpWriteTimeout,
		IdleTimeout:                  httpIdleTimeout,
		MaxHeaderBytes:               0,
		MaxHeaderValueCount:          0,
		TLSNextProto:                 nil,
		ConnState:                    nil,
		ErrorLog:                     nil,
		BaseContext: func(_ net.Listener) context.Context {
			return ctx
		},
		ConnContext:           nil,
		HTTP2:                 nil,
		Protocols:             nil,
		DisableClientPriority: false,
	}

	context.AfterFunc(ctx, func() {
		_ = httpServer.Shutdown(context.Background())
	})

	listener, err := net.Listen("tcp", httpServer.Addr)
	if err != nil {
		if stack := utils.GetErrorStack(err); stack != "" {
			log.Println(stack)
		}

		panic(err)
	}

	runAsUser := os.Getenv("RUN_AS_USER")
	if os.Geteuid() == 0 {
		if runAsUser == "" {
			panic("RUN_AS_USER is required when running as root")
		}
		if err := dropPrivileges(runAsUser); err != nil {
			panic(err)
		}
	}

	if httpServer.TLSConfig != nil {
		err = httpServer.ServeTLS(listener, "", "")
	} else {
		err = httpServer.Serve(listener)
	}

	switch err {
	case http.ErrServerClosed:
	default:
		if stack := utils.GetErrorStack(err); stack != "" {
			log.Println(stack)
		}

		panic(err)
	}

	for _, barrier := range barriers {
		barrier.Wait()
	}
}

func getScoreEngineMaxLifetime() time.Duration {
	env := "SCORE_ENGINE_MAX_LIFETIME"
	maxLifetime := defaultScoreEngineMaxLifetime

	if value, present := os.LookupEnv(env); present {
		lifetime, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			slog.Warn("discarding non-numeric environment variable", "env", env, "error", err)
		} else {
			maxLifetime = time.Duration(lifetime) * time.Second
		}
	}

	return maxLifetime
}

func setupMux(
	repo *repository.Database,
	authorizer *authorizer.Authorizer,
	eventBroker domain.EventBroker,
	resultKeeper *scores.Keeper,
	scoreEngineManager *scores.ScoreEngineManager,
	scrubber *scrubber.Scrubber,
	pointValueKeeper *scores.PointValueKeeper,
	sessionService *sessions.Service,
	emailProvider emaildelivery.Provider,
	otpHasher *emailotp.Hasher,
) *rest.Mux {
	competitorUseCase := usecases.CompetitorUseCase{
		Repo:             repo,
		Authorizer:       authorizer,
		EventBroker:      eventBroker,
		ResultKeeper:     resultKeeper,
		PointValueKeeper: pointValueKeeper,
	}

	competitionUseCase := usecases.CompetitionUseCase{
		UUIDGenerator:      &uuidGenerator{},
		Authorizer:         authorizer,
		Repo:               repo,
		ResultKeeper:       resultKeeper,
		ScoreEngineManager: scoreEngineManager,
		EventBroker:        eventBroker,
	}

	categoryUseCase := usecases.CategoryUseCase{
		Authorizer: authorizer,
		Repo:       repo,
	}

	problemUseCase := usecases.ProblemUseCase{
		Repo:        repo,
		Authorizer:  authorizer,
		EventBroker: eventBroker,
	}

	tickUseCase := usecases.TickUseCase{
		Repo:        repo,
		Authorizer:  authorizer,
		EventBroker: eventBroker,
	}

	scoreEngineUseCase := usecases.ScoreEngineUseCase{
		Repo:               repo,
		Authorizer:         authorizer,
		ScoreEngineManager: scoreEngineManager,
	}

	raffleUseCase := usecases.RaffleUseCase{
		Repo:        repo,
		Authorizer:  authorizer,
		EventBroker: eventBroker,
	}

	identityUseCase := usecases.IdentityUseCase{
		Repo:       repo,
		Authorizer: authorizer,
	}

	organizerUseCase := usecases.OrganizerUseCase{
		Repo:          repo,
		Authorizer:    authorizer,
		UUIDGenerator: &uuidGenerator{},
	}

	healthUseCase := usecases.HealthUseCase{
		ScoreEngineManager: scoreEngineManager,
		ResultKeeper:       resultKeeper,
		Scrubber:           scrubber,
		PointValueKeeper:   pointValueKeeper,
	}

	statsUseCase := usecases.StatsUseCase{Repo: repo}

	mux := rest.NewMux()
	mux.RegisterMiddleware(rest.CORS)
	appOrigin := os.Getenv("APP_ORIGIN")
	if appOrigin == "" {
		appOrigin = "https://climblive.app"
	}
	requestSecurity, err := rest.RequestSecurity(appOrigin)
	if err != nil {
		panic("APP_ORIGIN must be an exact HTTPS origin (HTTP is allowed only for local development hosts)")
	}
	mux.RegisterMiddleware(requestSecurity)
	rest.InstallSessionHandler(mux, sessionService)
	rest.InstallEmailAuthHandler(
		mux,
		&usecases.EmailAuthUseCase{
			Repo:     repo,
			Hasher:   otpHasher,
			Delivery: emailProvider,
			Sessions: sessionService,
			Roles:    &roles.Assigner{Repo: repo},
		},
	)
	mux.RegisterMiddleware(authorizer.Middleware)
	grantCodec, err := grantjwt.New(appOrigin, os.Getenv("GRANT_SIGNING_KEY"))
	if err != nil {
		panic(err)
	}
	rest.InstallRecoveryHandler(mux, &usecases.RecoveryUseCase{
		Repo: repo, Authorizer: authorizer, Grants: &grants.Service{Codec: grantCodec},
		Sessions: sessionService, Roles: &roles.Assigner{Repo: repo}, EventBroker: eventBroker,
	})
	rest.InstallRegistrationHandler(mux, &usecases.RegistrationUseCase{
		Repo: repo, Authorizer: authorizer, Grants: &grants.Service{Codec: grantCodec},
		Sessions: sessionService, Roles: &roles.Assigner{Repo: repo}, EventBroker: eventBroker,
	})
	rest.InstallDeviceHandler(mux, &usecases.DeviceUseCase{
		Repo: repo, Authorizer: authorizer, Sessions: sessionService,
		Roles: &roles.Assigner{Repo: repo}, Hasher: otpHasher,
	})

	mux.HandleFunc("OPTIONS", "/*", HandleCORSPreFlight)

	rest.InstallCompetitorHandler(mux, &competitorUseCase)
	rest.InstallTicketHandler(mux, &usecases.TicketUseCase{
		Repo: repo, Authorizer: authorizer, CodeGenerator: &registrationCodeGenerator{}, EventBroker: eventBroker, Roles: &roles.Assigner{Repo: repo},
	})
	rest.InstallCompetitionHandler(
		mux,
		&competitionUseCase,
		&categoryUseCase,
		&tickUseCase,
		&problemUseCase,
	)
	rest.InstallCategoryHandler(mux, &categoryUseCase)
	rest.InstallProblemHandler(mux, &problemUseCase)
	rest.InstallTickHandler(mux, &tickUseCase)
	rest.InstallEventHandler(mux, eventBroker, 10*time.Second)
	rest.InstallScoreEngineHandler(mux, &scoreEngineUseCase)
	rest.InstallRaffleHandler(mux, &raffleUseCase)
	rest.InstallIdentityHandler(mux, &identityUseCase)
	rest.InstallOrganizerHandler(mux, &organizerUseCase)
	rest.InstallHealthHandler(mux, &healthUseCase)
	rest.InstallStatsHandler(mux, &statsUseCase)

	return mux
}

func loadTLSConfig() *tls.Config {
	type certPair struct {
		cert string
		key  string
	}

	pairs := []certPair{
		{cert: os.Getenv("TLS_APP_CERT_FILE"), key: os.Getenv("TLS_APP_KEY_FILE")},
		{cert: os.Getenv("TLS_WWW_CERT_FILE"), key: os.Getenv("TLS_WWW_KEY_FILE")},
	}

	var certificates []tls.Certificate
	for _, p := range pairs {
		cert, err := tls.LoadX509KeyPair(p.cert, p.key)
		if err != nil {
			slog.Error("failed to load tls certificate", "cert", p.cert, "error", err)
			panic(err)
		}

		certificates = append(certificates, cert)
		slog.Info("loaded tls certificate", "cert", p.cert)
	}

	var config tls.Config
	config.Certificates = certificates
	config.MinVersion = tls.VersionTLS12

	return &config
}

func dropPrivileges(username string) error {
	u, err := user.Lookup(username)
	if err != nil {
		return errors.Wrap(err, 0)
	}

	gid, err := strconv.Atoi(u.Gid)
	if err != nil {
		return errors.Wrap(err, 0)
	}

	uid, err := strconv.Atoi(u.Uid)
	if err != nil {
		return errors.Wrap(err, 0)
	}

	if err := syscall.Setgid(gid); err != nil {
		return errors.Wrap(err, 0)
	}

	if err := syscall.Setuid(uid); err != nil {
		return errors.Wrap(err, 0)
	}

	slog.Info("dropped privileges", "uid", uid, "gid", gid)

	return nil
}

type httpRouter struct {
	wwwHost    string
	appHandler http.Handler
	wwwHandler http.Handler
}

func (h *httpRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host
	}

	if h.wwwHost != "" && strings.HasSuffix(host, h.wwwHost) {
		h.wwwHandler.ServeHTTP(w, r)
		return
	}

	h.appHandler.ServeHTTP(w, r)
}

func getFrameAncestors(env string) string {
	ancestors := strings.Fields(os.Getenv(env))
	if len(ancestors) == 0 {
		return "'none'"
	}

	return strings.Join(ancestors, " ")
}

func installAppStaticHandlers(mux *http.ServeMux) {
	csp := fmt.Sprintf(appCSP, getFrameAncestors("APP_FRAME_ANCESTORS"))
	apps := []struct {
		basePath string
		subDir   string
	}{
		{"/admin", "web/admin"},
		{"/scoreboard", "web/scoreboard"},
		{"/", "web/scorecard"},
	}

	for _, app := range apps {
		subFS, err := fs.Sub(webAssets, app.subDir)
		if err != nil {
			panic(err)
		}

		rest.InstallStaticHandler(mux, app.basePath, subFS, csp)
	}
}

func installWWWStaticHandlers(mux *http.ServeMux) {
	subFS, err := fs.Sub(webAssets, "web/www")
	if err != nil {
		panic(err)
	}

	rest.InstallStaticHandler(mux, "/", subFS, wwwCSP)
}

func noCacheHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		if r.TLS != nil {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}

func accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		start := time.Now()
		next.ServeHTTP(sw, r)
		duration := time.Since(start)

		logLevel := slog.LevelInfo

		if duration > time.Second && sw.Header().Get("Content-Type") != "text/event-stream" {
			logLevel = slog.LevelWarn
		}

		slog.Log(r.Context(), logLevel,
			"request handled",
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.status,
			"duration", duration,
			"user_agent", r.UserAgent(),
		)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(statusCode int) {
	w.status = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *statusWriter) FlushError() error {
	return http.NewResponseController(w.ResponseWriter).Flush()
}

func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
