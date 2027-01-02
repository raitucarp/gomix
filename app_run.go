package gomix

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"
)

// App configures the application from params and runs it: it generates a
// static site when Static is set, otherwise it serves until the process
// is asked to stop, by Ctrl+C or a SIGTERM, then stops gracefully, as
// RunApp does.
func App(params ...AppParam) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := newApplication(params...).run(ctx); err != nil {
		slog.Error("gomix: the app stopped", slog.Any("error", err))
		os.Exit(1)
	}
}

// RunApp runs the app params declare until ctx ends, then stops it
// gracefully: readiness says no, the server takes no new request,
// sockets close with CloseServiceRestart and streams end, the requests
// under way finish, and the OnServerShutdown hooks run, all within
// ShutdownTimeout. It returns why the app could not start or stop
// cleanly, or nil.
//
//	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
//	defer stop()
//	if err := RunApp(ctx, Port(8080), Web(...)); err != nil {
//		log.Fatal(err)
//	}
func RunApp(ctx context.Context, params ...AppParam) error {
	return newApplication(params...).run(ctx)
}

// serve listens on the app's host and port and serves until ctx ends.
func (app *Application) serve(ctx context.Context) error {
	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", app.host, app.port))
	if err != nil {
		return err
	}
	return app.serveOn(ctx, listener)
}

// serveOn serves the app on listener until ctx ends, then stops it.
func (app *Application) serveOn(ctx context.Context, listener net.Listener) error {
	server := &http.Server{
		Handler:      app.handler(),
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}
	if err := app.runStarting(ctx); err != nil {
		listener.Close()
		return errors.Join(err, app.runStopping())
	}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	app.logOf().Info("listening", slog.String("app", app.name), slog.String("address", listener.Addr().String()))
	select {
	case err := <-served:
		return errors.Join(err, app.runStopping())
	case <-ctx.Done():
	}
	return app.shutdown(server)
}

// shutdown stops server gracefully within the app's ShutdownTimeout.
func (app *Application) shutdown(server *http.Server) error {
	life := app.lifecycle
	deadline, cancel := context.WithTimeout(context.Background(), life.timeout)
	defer cancel()
	app.logOf().Info("stopping", slog.Duration("timeout", life.timeout), slog.Int("connections", life.liveCount()))
	life.draining.Store(true)
	if life.drainDelay > 0 {
		select {
		case <-time.After(life.drainDelay):
		case <-deadline.Done():
		}
	}
	life.closeLive()
	var failures []error
	if err := server.Shutdown(deadline); err != nil {
		failures = append(failures, fmt.Errorf("gomix: requests still under way: %w", err))
	}
	if err := life.waitLive(deadline); err != nil {
		failures = append(failures, fmt.Errorf("gomix: %d sockets and streams still open: %w", life.liveCount(), err))
		server.Close()
	}
	failures = append(failures, app.runStoppingWithin(deadline))
	err := errors.Join(failures...)
	if err != nil {
		app.logOf().Error("stopped", slog.Any("error", err))
	} else {
		app.logOf().Info("stopped")
	}
	return err
}

// runStarting runs the OnServerStart hooks in order, then starts the
// services, such as the job runner.
func (app *Application) runStarting(ctx context.Context) error {
	ctx = app.hookContext(ctx)
	for _, hook := range app.lifecycle.starting {
		if err := hook(ctx); err != nil {
			return fmt.Errorf("gomix: start: %w", err)
		}
	}
	for _, service := range app.lifecycle.services {
		if err := service.start(ctx); err != nil {
			return fmt.Errorf("gomix: start: %w", err)
		}
	}
	return nil
}

// hookContext is ctx as lifecycle hooks get it: carrying the job runner,
// so a hook may enqueue jobs.
func (app *Application) hookContext(ctx context.Context) context.Context {
	if app.jobs != nil {
		return app.jobs.within(ctx)
	}
	return ctx
}

// runStopping runs the OnServerShutdown hooks within the app's timeout.
func (app *Application) runStopping() error {
	deadline, cancel := context.WithTimeout(context.Background(), app.lifecycle.timeout)
	defer cancel()
	return app.runStoppingWithin(deadline)
}

// runStoppingWithin stops the services, then runs the OnServerShutdown
// hooks, the last added first, under deadline.
func (app *Application) runStoppingWithin(deadline context.Context) error {
	var failures []error
	for _, service := range slices.Backward(app.lifecycle.services) {
		if err := service.stop(deadline); err != nil {
			failures = append(failures, fmt.Errorf("gomix: stop: %w", err))
		}
	}
	deadline = app.hookContext(deadline)
	for _, hook := range slices.Backward(app.lifecycle.stopping) {
		if err := hook(deadline); err != nil {
			failures = append(failures, fmt.Errorf("gomix: stop: %w", err))
		}
	}
	return errors.Join(failures...)
}
