package gomix

import "time"

// OnServerStart runs hook as the server starts, before it takes a
// request, such as to connect to a database or start workers; a hook
// that fails stops the app from starting. Hooks run in the order given.
func OnServerStart(hook LifecycleHook) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			app.lifecycle.starting = append(app.lifecycle.starting, hook)
		}
	}
}

// OnServerShutdown runs hook as the server stops, once every request,
// socket and stream has ended or the shutdown's time is up: to finish
// work, flush what is buffered, or close a database. Hooks run in the
// reverse of the order given, so what started first stops last.
func OnServerShutdown(hook LifecycleHook) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			app.lifecycle.stopping = append(app.lifecycle.stopping, hook)
		}
	}
}

// ShutdownTimeout is how long the server may take to stop once asked,
// such as by Ctrl+C or a SIGTERM from the platform: 30 seconds unless
// given. What has not ended by then is cut off.
func ShutdownTimeout(timeout time.Duration) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			app.lifecycle.timeout = timeout
		}
	}
}

// ShutdownDrainDelay is how long the server, once asked to stop, keeps
// answering while its readiness says no, so a load balancer stops sending
// it requests before it stops taking them. None unless given.
func ShutdownDrainDelay(delay time.Duration) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			app.lifecycle.drainDelay = delay
		}
	}
}
