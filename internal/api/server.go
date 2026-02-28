package api

import (
	"context"
	"database/sql"
	"engine/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Server struct {
	engine  *gin.Engine
	httpSrv *http.Server
	db      *sql.DB
	addr    string
	version string
}

func New(addr, version string, db *sql.DB) *Server {
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()
	r.Use(gin.Recovery())

	s := &Server{
		engine:  r,
		db:      db,
		addr:    addr,
		version: version,
	}

	r.GET("/", s.rootHandler)
	r.GET("/health", s.healthz)
	r.GET("/version", s.versionHandler)
	r.GET("/apps", s.listAppsHandler)
	r.POST("/apps/apply", s.applyHandler)

	s.httpSrv = &http.Server{
		Addr:    addr,
		Handler: r,
	}

	return s
}

func (s *Server) Start() error {
	return s.httpSrv.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpSrv.Shutdown(ctx)
}

func (s *Server) rootHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "AI Engine is running",
		"version": s.version,
		"routes": []string{
			"/",
			"/health",
			"/version",
			"/apps",
		},
	})
}

func (s *Server) healthz(c *gin.Context) {
	c.String(http.StatusOK, "ok\n")
}

func (s *Server) versionHandler(c *gin.Context) {
	c.String(http.StatusOK, s.version+"\n")
}

func (s *Server) applyHandler(c *gin.Context) {
	var app models.App
	if err := c.ShouldBindJSON(&app); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `INSERT INTO apps (name, image) VALUES (?, ?)`
	result, err := s.db.Exec(query, app.Name, app.Image)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save app"})
		return
	}

	id, _ := result.LastInsertId()
	app.ID = int(id)

	c.JSON(http.StatusCreated, app)
}

func (s *Server) listAppsHandler(c *gin.Context) {
	rows, err := s.db.Query("SELECT id, name, image, created_at FROM apps ORDER BY created_at DESC")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch apps"})
		return
	}
	defer rows.Close()

	var apps []models.App
	for rows.Next() {
		var app models.App
		if err := rows.Scan(&app.ID, &app.Name, &app.Image, &app.CreatedAt); err != nil {
			continue
		}
		apps = append(apps, app)
	}

	if apps == nil {
		apps = []models.App{}
	}

	c.JSON(http.StatusOK, apps)
}

func (s *Server) Addr() string {
	return s.addr
}
