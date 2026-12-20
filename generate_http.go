package main

import (
	"fmt"
	"os"
)

func main() {
	files := map[string]string{
		"http/echo.go": `package http

import (
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/mateothegreat/chefanna-rest/conf"
	"github.com/mateothegreat/chefanna-rest/monitoring"
)

func NewEcho() *echo.Echo {
	e := echo.NewWithConfig(echo.Config{NoGroupAutoRegister404Routes: true})
	e.Use(monitoring.OtelMiddleware)

	var origins []string
	for _, o := range strings.Split(conf.Config.CORS.AllowedOrigins, ",") {
		o = strings.TrimSpace(o)
		if o != "" {
			origins = append(origins, o)
		}
	}

	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: origins,
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "X-Requested-With", "Content-Type", "Accept", "Authorization"},
	}))

	monitoring.HealthRouter(e)

	// ROUTER REGISTRATION BLOCK
	// End ROUTER REGISTRATION BLOCK

	return e
}
`,
		"http/echo_test.go": `package http

import (
	"net/http/httptest"
	"testing"

	"github.com/mateothegreat/chefanna-rest/conf"
)

func TestNewEcho(t *testing.T) {
	conf.Config = &conf.Conf{}
	conf.Config.CORS.AllowedOrigins = "http://localhost:5173,https://chefanna.co"

	e := NewEcho()

	req := httptest.NewRequest("GET", "/livez", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Errorf("expected 200 for /livez, got %d", rec.Code)
	}

	req = httptest.NewRequest("OPTIONS", "/livez", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Errorf("expected CORS header for allowed origin, got %s", rec.Header().Get("Access-Control-Allow-Origin"))
	}

	req = httptest.NewRequest("OPTIONS", "/livez", nil)
	req.Header.Set("Origin", "http://notallowed.com")
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("expected no CORS header for disallowed origin")
	}

	req = httptest.NewRequest("GET", "/nope", nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 404 {
		t.Errorf("expected 404 for unknown route, got %d", rec.Code)
	}
}
`,
		"server/server.go": `package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/conf"
	"github.com/mateothegreat/chefanna-rest/database"
	resthttp "github.com/mateothegreat/chefanna-rest/http"
	"github.com/mateothegreat/chefanna-rest/monitoring"
	"github.com/mateothegreat/chefanna-rest/rbac"
	"github.com/mateothegreat/multilog"
)

func Start(port int) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	StartContext(ctx, port)
}

func StartContext(ctx context.Context, port int) {
	if multilog.Loggers == nil || len(multilog.Loggers) == 0 {
		logger := multilog.NewConsoleLogger(&multilog.NewConsoleLoggerArgs{
			Level:  multilog.TRACE,
			Format: multilog.FormatText,
		})
		multilog.RegisterLogger(multilog.LogMethod("console"), logger)
	}

	conf.Init()

	if port == 0 {
		port = conf.Config.Port
	}

	database.Connect(conf.Config.Database.URI)

	if err := rbac.EnsureDefaultRoles(); err != nil {
		multilog.Fatal("server", "ensure default roles", map[string]interface{}{"error": err.Error()})
	}

	shutdownTracer, err := monitoring.InitTracer()
	if err != nil {
		multilog.Warn("server", "init tracer failed", map[string]interface{}{"error": err.Error()})
	}

	e := resthttp.NewEcho()

	multilog.Info("server", "starting server", map[string]interface{}{"port": port})

	startErr := echo.StartConfig{
		Address:         fmt.Sprintf(":%d", port),
		GracefulTimeout: 10 * time.Second,
	}.Start(ctx, e)

	multilog.Info("server", "server stopped", nil)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if shutdownTracer != nil {
		shutdownTracer(shutdownCtx)
	}
	database.Disconnect()

	if startErr != nil && !errors.Is(startErr, http.ErrServerClosed) && !errors.Is(startErr, context.Canceled) {
		multilog.Fatal("server", "server error", map[string]interface{}{"error": startErr.Error()})
	}
}
`,
		"main.go": `package main

import "github.com/mateothegreat/chefanna-rest/server"

// @title ChefAnna REST API
// @version 1.0
// @description Content API for ChefAnna.co: recipes, academy courses and lessons, and blog posts.
// @host localhost:8888
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Bearer <token>
func main() {
	server.Start(0)
}
`,
	}

	for name, content := range files {
		var path string
		if name == "main.go" {
			path = ""
		} else {
			// Extract folder
			lastSlash := -1
			for i := len(name) - 1; i >= 0; i-- {
				if name[i] == '/' {
					lastSlash = i
					break
				}
			}
			path = name[:lastSlash]
		}
		
		if path != "" {
			os.MkdirAll("/Users/mateo/workspace/chefanna.co/restskill/rest/"+path, 0755)
			err := os.WriteFile("/Users/mateo/workspace/chefanna.co/restskill/rest/"+name, []byte(content), 0644)
			if err != nil {
				panic(err)
			}
		} else {
			err := os.WriteFile("/Users/mateo/workspace/chefanna.co/restskill/rest/"+name, []byte(content), 0644)
			if err != nil {
				panic(err)
			}
		}
	}
	fmt.Println("wrote http-server files")
}
