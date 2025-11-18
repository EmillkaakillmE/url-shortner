package save

import (
	resp "UrlShortener/internal/lib/api/response"
	"UrlShortener/internal/lib/logger/slogUtil"
	"UrlShortener/internal/lib/random"
	"UrlShortener/internal/storage"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
)

type Request struct {
	URL   string `json:"url" validate:"required,url"`
	Alias string `json:"alias,omitempty"`
}

type Response struct {
	resp.Response
	Alias string `json:"alias,omitempty"`
}

type URLSaver interface {
	SaveURL(urlToSave string, alias string) (int64, error)
}

type URLCache interface {
	SetURL(alias string, url string, time time.Duration) error
	GetUsedAliases() ([]string, error)
}

const aliasLength = 6

func New(log *slog.Logger, urlSaver URLSaver, cache URLCache) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.url.save.New"
		log = log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		var req Request
		err := render.DecodeJSON(r.Body, &req)

		if err != nil {
			log.Error("Failed to decode request", slogUtil.Err(err))
			render.JSON(w, r, resp.Error("Failed to decode request"))
			return
		}

		log.Info("Saving url", slog.Any("Request", req))

		if err := validator.New().Struct(req); err != nil {
			log.Error("Invalid request", slogUtil.Err(err))
			render.JSON(w, r, resp.ValidationError(err.(validator.ValidationErrors)))
			return
		}

		alias := req.Alias
		if alias == "" {
			alias = random.GetUniqueRandomString(aliasLength, cache)
		}

		id, err := urlSaver.SaveURL(req.URL, alias)
		if errors.Is(err, storage.ErrUrlExists) {
			log.Info("Url already exists", slog.String("alias", alias), slog.String("url", req.URL))

			render.JSON(w, r, resp.Error("Url already exists"))
			return
		}
		if err != nil {
			log.Error("Failed to save url", slogUtil.Err(err))
			render.JSON(w, r, resp.Error("Failed to save url"))
			return
		}
		log.Info("Url saved", slog.Int64("id", id), slog.String("alias", alias), slog.String("url", req.URL))

		err = cache.SetURL(alias, req.URL, time.Hour*24)
		if err != nil {
			log.Error("Failed to set url in cache", slogUtil.Err(err))
			render.JSON(w, r, resp.Error("Failed to set url in cache"))
			return
		}

		render.JSON(w, r, Response{
			Response: resp.OK(),
			Alias:    alias,
		})
	}
}
