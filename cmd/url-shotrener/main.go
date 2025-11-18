package main

import (
	"UrlShortener/internal/config"
	"UrlShortener/internal/http-server/handlers/url/redirect"

	//"UrlShortener/internal/http-server/handlers/url/redirect"
	"UrlShortener/internal/http-server/handlers/url/save"
	"UrlShortener/internal/http-server/middleware/logger"
	"UrlShortener/internal/lib/logger/handlers/slogpretty"
	"UrlShortener/internal/lib/logger/slogUtil"
	"UrlShortener/internal/storage/postgres"
	"UrlShortener/internal/storage/redis"
	"log/slog"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const (
	envLocal = "local"
	envProd  = "prod"
	envTest  = "test"
	envDev   = "dev"
)

func main() {
	cfg := config.MustLoad()

	log := setupLogger(cfg.Node)

	log.Info("starting url-shortener", slog.String("env", cfg.Node))
	log.Debug("debug messages are enabled")

	storage, err := postgres.New(cfg.DatabaseUrl, log)
	cache, err := redis.New(cfg.CacheUrl, log)
	if err != nil {
		log.Error("failed to init storage", slogUtil.Err(err))
		os.Exit(1)
	}
	_ = storage

	router := chi.NewRouter()
	//region Middleware
	router.Use(middleware.RequestID) //Всовывает в контекст каждого запроса уникальный ID, под которым можно объединить последующие логи
	router.Use(middleware.RealIP)    //Детектит IP пользователя
	//router.Use(middleware.Logger)    //Какой-то логгер для запросов...
	router.Use(logger.New(log))      // Наш логгер
	router.Use(middleware.Recoverer) // Восстанавливает работу приложения при панике\
	router.Use(middleware.URLFormat) // Добавляет шаблонизатор для URL в роутере
	//endregion
	router.Post("/api/url", save.New(log, storage, cache))
	router.Get("/{alias}", redirect.New(log, storage, cache))

	log.Info("Starting server on ", cfg.ApiAddress, "")
	srv := &http.Server{
		Addr:              cfg.ApiAddress,
		Handler:           router,
		ReadHeaderTimeout: cfg.Timeout,
		WriteTimeout:      cfg.Timeout,
		IdleTimeout:       cfg.IdleTimeout,
	}
	err = srv.ListenAndServe()
	if err != nil {
		log.Error("failed to start server", slogUtil.Err(err))
		os.Exit(1)
	}
}

func setupLogger(node string) *slog.Logger {
	var log *slog.Logger

	switch node {
	case envLocal:
		log = setupPrettyLog()

	case envDev:
		log = slog.New(
			slog.NewJSONHandler(
				os.Stdout,
				&slog.HandlerOptions{Level: slog.LevelDebug},
			),
		)
	case envTest:
		//TODO разобраться как писать не в os.Stdout, а в файл
		log = slog.New(
			slog.NewJSONHandler(
				os.Stdout,
				&slog.HandlerOptions{Level: slog.LevelDebug},
			),
		)

	case envProd:
		log = slog.New(
			slog.NewJSONHandler(
				os.Stdout,
				&slog.HandlerOptions{Level: slog.LevelInfo},
			),
		)
	}

	return log
}

func setupPrettyLog() *slog.Logger {
	opts := slogpretty.PrettyHandlerOptions{
		SlogOpts: &slog.HandlerOptions{Level: slog.LevelDebug},
	}
	handler := opts.NewPrettyHandler(os.Stdout)

	return slog.New(handler)
}
