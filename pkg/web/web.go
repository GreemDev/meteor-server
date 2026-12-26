package web

import (
	"fmt"
	"meteor-server/pkg/web/api"
	"mime"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"meteor-server/pkg/auth"
	"meteor-server/pkg/core"
)

func Main() {
	err := mime.AddExtensionType(".jar", "application/java-archive")
	if err != nil {
		log.Err(err).Msg("Failed to add a MIME type for .jar files")
	}

	r := chi.NewRouter()

	api.InitStats()

	// Middlewares
	r.Use(middleware.RealIP)

	if core.GetConfig().Debug {
		r.Use(middleware.Logger)
	}

	r.Use(middleware.GetHead)
	r.Use(cors.AllowAll().Handler)
	r.Use(middleware.SetHeader("Connection", "close"))
	r.Use(middleware.Recoverer)

	// /api
	r.Route("/api", func(r chi.Router) {
		r.Get("/download", api.DownloadHandler)
		r.Get("/downloadBaritone", api.DownloadBaritoneHandler)

		r.Get("/stats", api.StatsHandler)

		r.Post("/recheckMaven", auth.TokenAuth(api.RecheckMavenHandler))
	})

	// Run server
	s := &http.Server{
		Addr:         fmt.Sprintf(":%d", core.GetConfig().Port),
		Handler:      r,
		WriteTimeout: 6 * time.Second,
		ReadTimeout:  6 * time.Second,
		IdleTimeout:  6 * time.Second,
	}

	log.Info().Msg("Listening on " + s.Addr)
	log.Fatal().Err(s.ListenAndServe()).Send()
}
