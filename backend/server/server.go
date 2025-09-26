package server

import (
	"log/slog"
	"net/http"
)

type (
	APIHandler   func(w http.ResponseWriter, r *http.Request) error
	Middleware   func(next APIHandler, w http.ResponseWriter, r *http.Request) APIHandler
	ErrorHanlder func(err error, w http.ResponseWriter, r *http.Request)
)

type Server struct {
	mux          *http.ServeMux
	Log          *slog.Logger
	errorHanlder ErrorHanlder
}

func New(log *slog.Logger, errorHandler ErrorHanlder) *Server {
	return &Server{
		Log:          log,
		mux:          http.NewServeMux(),
		errorHanlder: errorHandler,
	}
}

func (s *Server) Handle(pattern string, handler APIHandler) {
	s.mux.Handle(pattern, s.makeHTTPHanlder(handler))
}

func (s *Server) makeHTTPHanlder(handler APIHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := handler(w, r); err != nil {
			s.errorHanlder(err, w, r)
		}
	}
}
