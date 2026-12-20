package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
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

	p, err := strconv.Atoi(os.Getenv("PORT"))
	if err != nil {
		multilog.Fatal("server", "invalid port", map[string]interface{}{"error": err.Error()})
	}
	if p != 0 {
		port = p
	}

	database.Connect(conf.Config.Database.URI)

	if err := rbac.EnsureDefaultRoles(); err != nil {
		multilog.Fatal("server", "ensure default roles", map[string]interface{}{
			"error": err.Error(),
		})
	}

	shutdownTracer, err := monitoring.InitTracer()
	if err != nil {
		multilog.Warn("server", "init tracer failed", map[string]interface{}{
			"error": err.Error(),
		})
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

	if startErr != nil && !errors.Is(startErr, http.ErrServerClosed) &&
		!errors.Is(startErr, context.Canceled) {
		multilog.Fatal("server", "server error", map[string]interface{}{"error": startErr.Error()})
	}
}
