package webserver

import (
	"context"
	"net/http"

	"github.com/amritraaz909/url-shortener-linkanalytics/webserver/handlers"
	"github.com/gin-gonic/gin"
)

// Server wraps the gin engine and the underlying http.Server so main.go can
// start it and shut it down gracefully without knowing about gin directly.
type Server struct {
	engine     *gin.Engine
	httpServer *http.Server
}

func New(addr string, urlHandler *handlers.URLHandler) *Server {
	engine := gin.Default()
	registerRoutes(engine, urlHandler)

	return &Server{
		engine:     engine,
		httpServer: &http.Server{Addr: addr, Handler: engine},
	}
}

func registerRoutes(engine *gin.Engine, h *handlers.URLHandler) {
	engine.POST("/shorten", h.Shorten)
	engine.GET("/:code", h.Redirect)
}

// Run blocks serving HTTP until the server is shut down or fails to start.
func (s *Server) Run() error {
	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

// Shutdown gracefully stops the server, waiting for in-flight requests to
// finish or ctx to be cancelled, whichever comes first.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}
