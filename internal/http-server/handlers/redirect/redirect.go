package redirect

import (
	"errors"
	"log/slog"
	"net/http"

	resp "github.com/gen0cid/url-shortener/internal/lib/api/response"
	"github.com/gen0cid/url-shortener/internal/lib/logger/sl"
	"github.com/gen0cid/url-shortener/internal/storage"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

type URLGetter interface {
	GetURL(alias string) (string, error)
}

func New(log *slog.Logger, urlGetter URLGetter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.redirect.New"

		log = log.With(
			slog.String("op", op))
		slog.String("request_id", middleware.GetReqID(r.Context()))



		alias := chi.URLParam(r, "alias")
		if alias == "" {

			log.Info("alias is empty")

			render.JSON(w, r, resp.Error("invalid request"))

			return
		}

		url, err := urlGetter.GetURL(alias)
		if err != nil {
			if errors.Is(err, storage.ErrURLNotFound) {
				log.Info("url not found")
				render.JSON(w, r, resp.Error("url not found"))
				return
			}

			log.Error("failed to get url from storage", sl.Err(err))
			render.JSON(w, r, resp.Error("url not found"))
			return
		}

		log.Info("got url from storage", slog.String("url", url))

		http.Redirect(w, r, url, http.StatusFound)
	}

}
