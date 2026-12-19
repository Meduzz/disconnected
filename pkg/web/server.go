package web

import (
	"errors"
	"fmt"

	"github.com/Meduzz/disconnected/pkg/filters"
	"github.com/Meduzz/disconnected/pkg/handler"
	"github.com/Meduzz/dsl/app"
	"github.com/Meduzz/dsl/endpoint"
	serviceref "github.com/Meduzz/dsl/serviceRef"
	"github.com/Meduzz/helper/fp/slice"
	"github.com/Meduzz/helper/utilz"
	"github.com/Meduzz/quickapi/http"
	"github.com/Meduzz/quickapi/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type (
	Server struct {
		srv  *gin.Engine
		port string
	}
)

func HttpServer(fn func(*Server) error) error {
	srv := gin.Default()

	s := &Server{
		srv:  srv,
		port: "8080",
	}

	err := fn(s)

	if err != nil {
		return err
	}

	port := utilz.Env("PORT", s.port)

	return srv.Run(fmt.Sprintf(":%s", port))
}

// WithPort - override the default port (DefaultPort) the http server listens on.
// A PORT env variable still takes precedence.
func (s *Server) WithPort(port int) {
	s.port = fmt.Sprintf("%d", port)
}

// Quickapi - mount entities at mount prefixed by contextPath if not present.
func (s *Server) Quickapi(mount string, db *gorm.DB, config *http.Config, entities ...model.Entity) {
	path := mount

	api := s.srv.Group(path)

	http.For(db, api, config, entities...)
}

// Static - mount root at mount, including contextPath if not already present.
func (s *Server) Static(mount string, root string) {
	s.srv.Static(mount, root)
}

// SPA - send file for all unknown routes
func (s *Server) SPA(file string) {
	s.srv.NoRoute(func(ctx *gin.Context) {
		ctx.File(file)
	})
}

// WithRouter - acts as the escape valve for all other cases.
func (s *Server) WithRouter(fn func(*gin.Engine) error) error {
	return fn(s.srv)
}

// Endppoint - turn a dsl endpoint into a gin endpoint
func (s *Server) Endpoint(ctxPath string, e *endpoint.Endpoint) error {
	webHandler := handler.HandlerRegistry.WebHandler(e.Name)
	if webHandler != nil {
		path := e.Route.Path
		if ctxPath != "" {
			path = fmt.Sprintf("%s%s", ctxPath, path)
		}

		s.srv.Handle(e.Route.Method, path, webHandler)

		return nil
	}

	return fmt.Errorf("no webHandler with name: %s", e.Name)
}

// WithApp - turn a dsl app into a set of gin endpoints
func (s *Server) WithApp(it *app.App, only ...serviceref.ServiceRef) error {
	webs := filters.FetchEndpointsByType(it, endpoint.HttpKind, only...)

	return slice.Fold(webs, nil, func(e *endpoint.Endpoint, agg error) error {
		err := s.Endpoint(it.ContextPath, e)

		if err != nil {
			if agg != nil {
				return errors.Join(agg, err)
			}
			return err
		}

		return agg
	})
}
