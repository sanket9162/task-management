package main

import (
	"net/http"
	"strings"
	"task-managements-system/internal/config"
	"task-managements-system/internal/handler"
	"task-managements-system/internal/middleware"
	"testing"

	"github.com/go-chi/chi/v5"
)

func Test_route(t *testing.T) {
	var registered = []struct {
		route  string
		method string
	}{
		{"/", "GET"},
		{"/register", "POST"},
		{"/login", "POST"},
		{"/refresh", "POST"},
		{"/logout", "GET"},
	}

	// We need to initialize the application struct.
	// Since we are only checking route registration and not execution,
	// we can pass nil for dependencies, BUT routes() accesses app.handler and app.middleware.
	// So we need to mock or initialize them minimally to avoid nil pointer panics during route registration.

	// Note: In a real scenario, we'd mock these. For now, let's try to pass just enough to make routes() run.
	// However, app.routes() explicitly uses app.handler.Home, app.middleware.Auth etc.
	// If these are nil, it might panic depending on how chi registers them.
	// Chi registers function pointers. If app.handler is nil, app.handler.Home will panic.

	// Let's create a minimal app with dummy handlers.
	app := &application{
		config:  &config.Config{},
		handler: &handler.Handler{}, // These methods need to exist. Handler struct exists but methods might rely on Repo.
		// Wait, we are just passing method references to mux.Get.
		// As long as the method signature matches, it's fine.
		// But `app.handler` must be non-nil.
		middleware: &middleware.Middleware{}, // Same here.
	}

	// We need to make sure Handler and Middleware are valid structs.
	// In main.go they are.

	mux := app.routes()

	chiRoutes := mux.(chi.Routes)
	for _, route := range registered {
		// check to see if the route exits
		if !routeExists(route.route, route.method, chiRoutes) {
			t.Errorf("route %s is not registered", route.route)
		}

	}
}

func routeExists(testRoute, testMethod string, chiRoute chi.Routes) bool {
	found := false

	_ = chi.Walk(chiRoute, func(method string, route string, handler http.Handler, middlewares ...func(http.Handler) http.Handler) error {
		if strings.EqualFold(method, testMethod) && strings.EqualFold(route, testRoute) {
			found = true
		}
		return nil
	})
	return found
}
