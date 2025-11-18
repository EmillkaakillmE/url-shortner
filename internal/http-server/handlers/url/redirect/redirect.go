package redirect

import (
	"UrlShortener/internal/lib/logger/slogUtil"
	"UrlShortener/internal/storage"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

type URLGetter interface {
	GetURL(alias string) (string, error)
}

type URLCache interface {
	GetURL(alias string) (string, error)
}

func New(log *slog.Logger, urlGetter URLGetter, cache URLCache) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.url.redirect.New"

		log = log.With(slog.String("op", op), slog.String("request_id", middleware.GetReqID(r.Context())))

		alias := chi.URLParam(r, "alias")
		if alias == "" {
			log.Info("alias is empty")
			render.JSON(w, r, render.M{"error": "alias is empty"})
			return
		}

		resUrl, err := cache.GetURL(alias)
		if err == nil {
			log.Info("redirecting to url from cache", slog.String("url", resUrl))
			http.Redirect(w, r, resUrl, http.StatusMovedPermanently)
			return
		}

		resURL, err := urlGetter.GetURL(alias)
		if errors.Is(err, storage.ErrUrlNotFound) {
			log.Info("url not found")
			render.JSON(w, r, render.M{"error": "url not found"})
			return
		}

		if err != nil {
			log.Error("failed to get url", slogUtil.Err(err))
			render.JSON(w, r, render.M{"error": "failed to get url"})
			return
		}

		log.Info("redirecting to url", slog.String("url", resURL))
		http.Redirect(w, r, resURL, http.StatusMovedPermanently)
	}
}
