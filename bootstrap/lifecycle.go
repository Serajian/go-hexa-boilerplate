package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
)

// component is a part of the app that takes work in (an HTTP server, a
// consumer, the scheduler) and runs until it is told to stop.
type component struct {
	name string
	// run blocks until ctx is done or stop is called, and returns nil after
	// such a requested stop. Returning earlier, nil or not, is a failure.
	run func(ctx context.Context) error
	// stop, if set, stops what cancelling ctx does not (an HTTP server). It
	// should wait for the work in flight until its ctx is done.
	stop func(ctx context.Context) error
}

// closer releases a resource the components use (a producer, the cache, the
// databases). Closers run after every component has stopped.
type closer struct {
	name  string
	close func(ctx context.Context) error
}

type exit struct {
	name string
	err  error
}

// runAll starts the components and blocks until ctx is done or one of them
// fails, returns or panics. Then it shuts down: it cancels the components,
// calls their stop, waits for them, and runs the closers in order. All of the
// shutdown shares one timeout; the closers run even when it is spent. It
// returns every error met on the way, joined.
func runAll(
	ctx context.Context,
	log *logger.Logger,
	timeout time.Duration,
	components []component,
	closers []closer,
) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	exits := make(chan exit, len(components))
	for _, c := range components {
		go func() { exits <- exit{name: c.name, err: guard(runCtx, log, c)} }()
	}

	var errs []error
	running := len(components)
	select {
	case <-ctx.Done():
		log.Warn(ctx, "shutdown requested")
	case e := <-exits:
		running--
		if e.err == nil {
			e.err = errors.New("stopped on its own")
		}
		errs = append(errs, fmt.Errorf("%s: %w", e.name, e.err))
		log.Error(
			ctx,
			"component failed, shutting down",
			"component",
			e.name,
			"error",
			e.err.Error(),
		)
	}
	cancel()

	// the shutdown must not be cut short by the ctx that asked for it
	shutdownCtx, cancelShutdown := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancelShutdown()

	for _, c := range components {
		if c.stop == nil {
			continue
		}
		if err := c.stop(shutdownCtx); err != nil {
			errs = append(errs, fmt.Errorf("stop %s: %w", c.name, err))
		}
	}

wait:
	for ; running > 0; running-- {
		select {
		case e := <-exits:
			if e.err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", e.name, e.err))
			}
		case <-shutdownCtx.Done():
			errs = append(errs, fmt.Errorf("%d component(s) still running: %w", running, shutdownCtx.Err()))
			break wait
		}
	}

	for _, c := range closers {
		if err := c.close(shutdownCtx); err != nil {
			errs = append(errs, fmt.Errorf("close %s: %w", c.name, err))
		}
	}

	log.Info(ctx, "shutdown finished")
	return errors.Join(errs...)
}

// guard runs c and turns a panic into an error, so one component cannot take
// the process down without the others being stopped and the closers run.
func guard(ctx context.Context, log *logger.Logger, c component) (err error) {
	defer func() {
		if r := recover(); r != nil {
			log.Error(ctx, "component panicked",
				"component", c.name, "panic", r, "stack", string(debug.Stack()))
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return c.run(ctx)
}
