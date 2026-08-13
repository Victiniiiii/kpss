package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kpss/backend/internal/algo"
	"kpss/backend/internal/config"
	"kpss/backend/internal/questions"
	"kpss/backend/internal/tests"
)

type Server struct {
	cfg    *config.Config
	pool   *pgxpool.Pool
	store  *questions.Store
	tstSvc *tests.Service
	algo   *algo.Service
}

func NewServer(cfg *config.Config, pool *pgxpool.Pool, store *questions.Store, tstSvc *tests.Service, algoSvc *algo.Service) *Server {
	return &Server{cfg: cfg, pool: pool, store: store, tstSvc: tstSvc, algo: algoSvc}
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", s.handleHealth)

		r.Get("/konular", s.handleKonular)
		r.Get("/sorular", s.handleSorular)
		r.Get("/deneme-dagilimi", s.handleDenemeDagilimi)

		r.Group(func(r chi.Router) {
			r.Use(s.authMiddleware)
			r.Get("/me", s.handleMe)
			r.Post("/attempts", s.handleAttemptKaydet)
			r.Get("/attempts", s.handleAttempts)
			r.Get("/analiz", s.handleAnaliz)
		})
	})

	// Admin paneli: sayfa public (login gate'i gösterir),
	// yalnızca /admin/api/* JWT + is_admin ister.
	r.Route("/admin", func(r chi.Router) {
		r.Get("/", s.handleAdminPanel)
		r.Group(func(r chi.Router) {
			r.Use(s.adminAuth)
			r.Get("/api/konular", s.handleAdminKonular)
			r.Get("/api/cikmis", s.handleAdminCikmis)
			r.Get("/api/generated", s.handleAdminGenerated)
			r.Get("/api/konu-istatistik", s.handleAdminKonuIstatistik)
			r.Post("/api/uretim", s.handleAdminUretim)
			r.Post("/api/uretim/kaydet", s.handleAdminUretimKaydet)
			r.Get("/api/testler", s.handleAdminTestler)
			r.Post("/api/testler", s.handleAdminTestOlustur)
			r.Delete("/api/testler/{id}", s.handleAdminTestSil)
		})
	})

	return r
}
