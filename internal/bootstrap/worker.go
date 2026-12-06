package bootstrap

import (
	"context"
	"errors"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/jobs"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/messageconsumer"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/messageconsumer/event"
	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/messaging"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/scheduler"
)

// Worker runs the program that handles the messages of the queue and runs the
// scheduled jobs, until it is told to stop. It returns the exit code.
func Worker() int {
	return start("worker", runWorker)
}

func runWorker(ctx context.Context, cfg *config.Config, log *logger.Logger) error {
	router := messaging.NewRouter()
	app, err := initialize(ctx, cfg, cfg.MQ, router.Topics, log)
	if err != nil {
		return err
	}
	consumer, err := app.initConsumer(router)
	if err != nil {
		return errors.Join(err, app.close(ctx))
	}
	sched, err := app.initScheduler()
	if err != nil {
		return errors.Join(err, app.close(ctx))
	}
	return app.run(
		ctx,
		component{name: "kafka consumer", run: consumer},
		component{name: "scheduler", run: func(ctx context.Context) error {
			sched.Start(ctx)
			return nil
		}},
	)
}

// initConsumer puts the message handlers on router and returns what reads their
// topics. A message they fail to handle goes to the producer.
func (app *App) initConsumer(router *messaging.Router) (func(context.Context) error, error) {
	consumer, err := app.messaging.KafkaConsumer()
	if err != nil {
		return nil, err
	}
	deadLetters, err := app.messaging.KafkaProducer()
	if err != nil {
		return nil, err
	}
	messageconsumer.Register(router, app.driving, messageconsumer.Topics{
		Game: event.GameTopics(app.cfg.Topics.Game),
	})
	return func(ctx context.Context) error {
		return consumer.Consume(ctx, router, deadLetters)
	}, nil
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
