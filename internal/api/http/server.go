package http

import (
	"context"
	"net/http"

	"testProjectGreenAPI/internal/api"
	"testProjectGreenAPI/internal/api/http/handlers"
	"testProjectGreenAPI/internal/api/http/presentors"
)

func NewServer(addr string) *server {
	mux := http.NewServeMux()

	return &server{
		server: &http.Server{
			Addr:                         addr,
			DisableGeneralOptionsHandler: true,
		},
		mux: mux,
	}
}

type server struct {
	mux    *http.ServeMux
	server *http.Server
}

func (s *server) Run(ctx context.Context) error {
	s.server.Handler = s.mux
	return s.server.ListenAndServe()
}

func (s *server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

func (s *server) RegisterRoutes(
	instances map[string]string,
	greenAPIInteractor api.GreenAPIUsecases,
) {
	// GreenAPI Handlers
	{
		presenter := presentors.NewGreenAPIPresenter()
		greenApi := handlers.NewGreenAPIHandlers(instances, greenAPIInteractor, presenter)
		s.mux.HandleFunc("OPTIONS /", greenApi.CORS)
		s.mux.HandleFunc("GET /getSettings", greenApi.GetSettings)
		s.mux.HandleFunc("GET /getStateInstance", greenApi.GetStateInstance)
		s.mux.HandleFunc("POST /sendMessage", greenApi.SendMessage)
		s.mux.HandleFunc("GET /sendFileByUrl", greenApi.SendFileByURL)
	}
}
