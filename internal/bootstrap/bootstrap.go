package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/cache"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/collector"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/hasher"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/limiter"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/logging"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/publisher"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/repository"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/token"
	tracingadapter "github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/tracing"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/jobs"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/messageconsumer"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/messageconsumer/event"
	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/boilerplate"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/user"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/httpserver"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/jwt"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/messaging"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/metrics"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/registry"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/scheduler"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/auth"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/deadletters"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/gameadmin"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/gameevents"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/health"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/monitoring"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/ratelimit"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/tracing"
)

// App encapsulates the application's core services.
type App struct {
	cfg         *config.Config
	log         *logger.Logger
	metrics     *metrics.Registry
	repo        *driven.Repository
	publisher   *driven.Publisher
	collector   *driven.MetricCollector
	limiter     *driven.RateLimiter
	hasher      *driven.Hasher
	token       *driven.Token
	driving     *driving.Container
	db          *registry.DBRegistry
	cache       *registry.CacheRegistry
	httpServer  *registry.HTTPServerRegistry
	rateLimiter *registry.RateLimiterRegistry
	messaging   *registry.MessagingRegistry
	consumer    *messaging.KafkaConsumer
	deadLetters *messaging.KafkaProducer // takes the messages the consumer fails to handle
	messages    *messaging.Router
	scheduler   *scheduler.Scheduler
}

// Initialize sets up the application's core services. When it fails it closes
// whatever it had already opened.
func Initialize(ctx context.Context, cfg *config.Config, log *logger.Logger) (_ *App, err error) {
	app := &App{cfg: cfg, log: log}
	defer func() {
		if err != nil {
			err = errors.Join(err, app.close(ctx))
		}
	}()

	// 0) initialize metrics
	app.metrics = metrics.New()

	// 1) initialize databases
	dbRegistry, err := registry.NewDBRegistry(ctx, cfg.Databases, log)
	if err != nil {
		return nil, err
	}
	app.db = dbRegistry

	rdb, err := dbRegistry.Redis()
	if err != nil {
		return nil, err
	}

	// 2) initialize cache
	cacheRegistry, err := registry.NewCacheRegistry(ctx, rdb, log)
	if err != nil {
		return nil, err
	}
	app.cache = cacheRegistry

	// 3) initialize rate limiter
	app.rateLimiter = registry.NewRateLimiterRegistry(ctx, rdb, log)

	// 4) initialize message queue
	mRegistry, err := registry.NewMessagingRegistry(ctx, cfg.MQ, cfg.App.Name, log)
	if err != nil {
		return nil, err
	}
	app.messaging = mRegistry
	if app.consumer, err = mRegistry.KafkaConsumer(); err != nil {
		return nil, err
	}
	if app.deadLetters, err = mRegistry.KafkaProducer(); err != nil {
		return nil, err
	}
	// its routes come last, in step 14; until then it is empty
	app.messages = messaging.NewRouter()

	// 5) initialize driven repository adapters
	if app.repo, err = app.initDrivenRepositoryAdapters(ctx); err != nil {
		return nil, err
	}

	// 6) initialize driven publisher adapters
	if app.publisher, err = app.initDrivenPublisherAdapters(ctx); err != nil {
		return nil, err
	}

	// 7) initialize driven metric collector adapters
	coll := app.initDrivenMetricCollectorAdapters(ctx)
	app.collector = coll

	// 8) initialize driven rate limiter adapters
	app.limiter = app.initDrivenRateLimiterAdapters(ctx)

	// 9) initialize driven hasher and token adapters
	app.hasher = app.initDrivenHasherAdapters(ctx)
	if app.token, err = app.initDrivenTokenAdapters(ctx); err != nil {
		return nil, err
	}

	// 10) initialize domain services and the use cases built on them
	app.driving = app.initUseCases(ctx)

	// 11) create the first admin, or nobody could log in
	if err = app.driving.Auth.EnsureAdmin(ctx, auth.EnsureAdminInput(cfg.FirstAdmin)); err != nil {
		return nil, fmt.Errorf("first admin: %w", err)
	}

	// 12) initialize httpserver server
	pages, err := httpserver.Templates()
	if err != nil {
		return nil, err
	}
	httpOpts := http.Options{
		Pages:          pages,
		Metrics:        app.metrics.Handler(),
		TrustedProxies: cfg.HTTPServer.TrustedProxies,
	}
	if !cfg.App.Stage.IsProd() {
		httpOpts.Docs = httpserver.Docs(cfg.App.AdminToken)
	}
	router := httpserver.NewRouter()
	http.Register(router, app.driving, httpOpts)
	app.httpServer = registry.NewHTTPServerRegistry(router, cfg.HTTPServer, log)

	// 13) initialize the scheduler and register the jobs on it
	if app.scheduler, err = app.initScheduler(); err != nil {
		return nil, err
	}

	// 14) register the message handlers; the consumer reads the topics they route
	messageconsumer.Register(app.messages, app.driving, messageconsumer.Topics{
		Game: event.GameTopics(cfg.Topics.Game),
	})

	app.log.Info(ctx, "finish initializing app")

	return app, nil
}

func (app *App) initDrivenRepositoryAdapters(ctx context.Context) (*driven.Repository, error) {
	boilerplateAdapters, err := repository.NewBoilerplateRepositories(app.db)
	if err != nil {
		return nil, err
	}
	gameRepo, err := repository.NewGameRepository(app.db)
	if err != nil {
		return nil, err
	}
	userRepo, err := repository.NewUserRepository(app.db)
	if err != nil {
		return nil, err
	}

	app.log.Info(ctx, "driven repository adapters initialized")

	return &driven.Repository{
		Boilerplate: boilerplateAdapters,
		Game:        cache.NewGameCache(gameRepo, app.cache), // service → cache → repository
		User:        userRepo,
	}, nil
}

func (app *App) initDrivenPublisherAdapters(ctx context.Context) (*driven.Publisher, error) {
	producer, err := app.messaging.KafkaProducer()
	if err != nil {
		return nil, err
	}

	app.log.Info(ctx, "driven publisher adapters initialized")

	return &driven.Publisher{
		Boilerplate: publisher.NewBoilerplatePublisher(producer),
		Game: publisher.NewGamePublisher(
			producer,
			publisher.GameTopics(app.cfg.Topics.Game),
		),
		DeadLetters: publisher.NewBoilerplateDeadLetters(producer, app.messages.Topics),
	}, nil
}

func (app *App) initDrivenMetricCollectorAdapters(ctx context.Context) *driven.MetricCollector {
	boilerplateMC := collector.NewBoilerplateMetricCollector(app.metrics)

	app.log.Info(ctx, "driven metric collector adapters initialized")
	return &driven.MetricCollector{
		Boilerplate: boilerplateMC,
	}
}

func (app *App) initDrivenRateLimiterAdapters(ctx context.Context) *driven.RateLimiter {
	local := limiter.NewBoilerplateRateLimiter(app.rateLimiter)

	app.log.Info(ctx, "driven rate limiter adapters initialized")
	return &driven.RateLimiter{
		// service → shared limiter → in-process limiter
		Boilerplate: limiter.NewBoilerplateSharedRateLimiter(
			local,
			app.rateLimiter.Shared,
			app.log,
		),
	}
}

func (app *App) initDrivenHasherAdapters(ctx context.Context) *driven.Hasher {
	app.log.Info(ctx, "driven hasher adapters initialized")
	return &driven.Hasher{User: hasher.UserHasher{}}
}

func (app *App) initDrivenTokenAdapters(ctx context.Context) (*driven.Token, error) {
	signer, err := jwt.New(app.cfg.JWT)
	if err != nil {
		return nil, err
	}

	app.log.Info(ctx, "driven token adapters initialized")
	return &driven.Token{User: token.NewUserTokenIssuer(signer)}, nil
}

// initUseCases builds the domain services and the use cases over them; driving
// adapters only ever receive use cases.
func (app *App) initUseCases(ctx context.Context) *driving.Container {
	// the app's health check asks each store, then the message queue
	checkers := slices.Concat(app.repo.Boilerplate,
		[]boilerplate.DrivenHealthChecker{app.publisher.Boilerplate})
	boilerplateService := boilerplate.NewService(
		checkers,
		app.collector.Boilerplate,
		app.limiter.Boilerplate,
		logging.New(app.log),
		tracingadapter.Tracer{},
		app.publisher.DeadLetters,
	)
	gameService := game.NewService(app.repo.Game, app.publisher.Game, logging.New(app.log))

	userService := user.NewService(app.repo.User, app.hasher.User, app.token.User)

	app.log.Info(ctx, "use cases initialized")

	return &driving.Container{
		Health:      health.New(boilerplateService),
		Monitoring:  monitoring.New(boilerplateService),
		Auth:        auth.New(userService),
		GameAdmin:   gameadmin.New(gameService),
		GameEvents:  gameevents.New(gameService),
		RateLimit:   ratelimit.New(boilerplateService),
		Tracing:     tracing.New(boilerplateService),
		DeadLetters: deadletters.New(boilerplateService),
	}
}

// initScheduler builds the scheduler, with the jobs on it.
func (app *App) initScheduler() (*scheduler.Scheduler, error) {
	sched, err := scheduler.New(app.cfg.App.Timezone, app.cfg.App.IsMaster, app.log)
	if err != nil {
		return nil, err
	}
	j := jobs.New(app.driving.Health, app.driving.DeadLetters, app.driving.Tracing)
	if err = j.Register(sched); err != nil {
		return nil, err
	}
	return sched, nil
}

// Run starts the app and blocks until ctx is done (the shutdown signal) or a
// component fails. Then it stops taking work in, waits for the work in flight,
// and only then closes the producers, the cache and the databases, all within
// the configured shutdown timeout.
func (app *App) Run(ctx context.Context) error {
	app.log.Info(ctx, "starting application")

	return runAll(ctx, app.log, app.cfg.HTTPServer.ShutdownTimeout,
		[]component{
			{name: "http server", run: app.httpServer.Start, stop: app.stopHTTP},
			{name: "kafka consumer", run: func(ctx context.Context) error {
				return app.consumer.Consume(ctx, app.messages, app.deadLetters)
			}},
			{name: "scheduler", run: func(ctx context.Context) error {
				app.scheduler.Start(ctx)
				return nil
			}},
			{name: "cache invalidation", run: app.cache.Listen},
		},
		app.closers(),
	)
}

// stopHTTP takes the app out of service before it closes the server:
// readiness answers 503 from now on, and the server keeps serving for the
// drain period, so a load balancer stops routing here while requests already
// on their way still land.
func (app *App) stopHTTP(ctx context.Context) error {
	app.driving.Health.Drain()
	select {
	case <-time.After(app.cfg.HTTPServer.ShutdownDrain):
	case <-ctx.Done():
	}
	return app.httpServer.Stop(ctx)
}

// closers lists, in closing order, what Initialize has opened so far.
func (app *App) closers() []closer {
	var cs []closer
	if app.messaging != nil {
		cs = append(cs, closer{name: "messaging", close: func(context.Context) error {
			return app.messaging.Close()
		}})
	}
	if app.cache != nil {
		cs = append(cs, closer{name: "cache", close: func(context.Context) error {
			app.cache.Close()
			return nil
		}})
	}
	if app.db != nil {
		cs = append(cs, closer{name: "databases", close: app.db.CloseAll})
	}
	return cs
}

// close runs the closers outside runAll, for a start-up that failed.
func (app *App) close(ctx context.Context) error {
	closers := app.closers()
	errs := make([]error, 0, len(closers))
	for _, c := range closers {
		errs = append(errs, c.close(ctx))
	}
	return errors.Join(errs...)
}
