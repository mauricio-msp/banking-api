package server

import (
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/gorilla/csrf"
	"github.com/mauricio-msp/banking-api/internal/services"
	"github.com/mauricio-msp/banking-api/internal/web/handlers"
)

type Server struct {
	router         *chi.Mux
	server         *http.Server
	accountService *services.AccountService
}

func NewServer(accountService *services.AccountService) *Server {
	return &Server{
		router:         chi.NewRouter(),
		accountService: accountService,
	}
}

func (s *Server) setupMiddlewares() {
	s.router.Use(middleware.Recoverer)
	s.router.Use(middleware.RequestID)
	s.router.Use(middleware.Logger)

	s.router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			println("Referer:", r.Referer())
			println("X-CSRF-Token:", r.Header.Get("X-CSRF-Token"))
			println("Cookie:", r.Header.Get("Cookie"))
			next.ServeHTTP(w, r)
		})
	})
}

func (s *Server) BindRoutes() {
	accountHandler := handlers.NewAccountHandler(s.accountService)

	s.setupMiddlewares()

	csrfMiddleware := csrf.Protect(
		[]byte(os.Getenv("CSRF_SECRET_TOKEN")),
		csrf.Secure(false), // Permite HTTP
		csrf.RequestHeader("X-CSRF-Token"),
		csrf.TrustedOrigins([]string{"http://localhost:9090"}), // Ainda necessário
		csrf.ErrorHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Log de erro detalhado
			println("CSRF ERROR:", r.Method, r.Referer(), r.Host)
			http.Error(w, "CSRF token inválido ou referer não permitido", http.StatusForbidden)
		})),
	)

	s.router.Use(csrfMiddleware)

	s.router.Route("/conta", func(r chi.Router) {
		r.Post("/", accountHandler.CreateAccountRoute)
		r.Get("/csrf-token", accountHandler.GetCSRFToken)

		r.Get("/{id}/saldo", accountHandler.GetBalanceRoute)
		r.Post("/{id}/deposito", accountHandler.DepositIntoAccountRoute)
		r.Post("/{id}/saque", accountHandler.WithdrawFromAccountRoute)
		r.Post("/transferencia", accountHandler.TransferBetweenAccountsRoute)
		r.Delete("/{id}", accountHandler.DeleteAccountRoute)
	})
}

func (s *Server) Start() error {
	s.server = &http.Server{
		Addr:         ":9090",
		Handler:      s.router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return s.server.ListenAndServe()
}
