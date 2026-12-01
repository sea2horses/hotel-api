package main

import (
	"context"
	"crypto/subtle"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"reflect"
	"strings"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	// Carga .env si existe; las variables ya definidas en el sistema tienen prioridad.
	_ = godotenv.Load()
	if m := os.Getenv("GIN_MODE"); m != "" {
		gin.SetMode(m) // Gin lee GIN_MODE antes de cargar el .env, así que lo aplicamos aquí
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, env("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/hotel?sslmode=disable"))
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("no se pudo conectar a PostgreSQL: %v", err)
	}

	store := &Store{db: pool}
	if err := store.Migrate(ctx); err != nil {
		log.Fatalf("migración: %v", err)
	}

	loc, err := time.LoadLocation("America/Managua")
	if err != nil {
		loc = time.FixedZone("CST", -6*3600) // Nicaragua no usa horario de verano
	}

	r := newRouter(&API{store: store, loc: loc}, pool)

	srv := &http.Server{
		Addr:              ":" + env("PORT", "8080"),
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
	}
	go func() {
		log.Printf("API escuchando en %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(shutdownCtx)
	log.Println("API detenida")
}

func newRouter(api *API, pool *pgxpool.Pool) *gin.Engine {
	// Que los errores de validación usen el nombre JSON ("correo") y no el del struct ("Correo").
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(func(f reflect.StructField) string {
			return strings.Split(f.Tag.Get("json"), ",")[0]
		})
	}

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.SetTrustedProxies(nil)

	// CORS: el sitio en GitHub Pages + Vite en local.
	origins := strings.Split(env("CORS_ORIGINS", "https://stemt323.github.io,http://localhost:5173,http://localhost:4173"), ",")
	r.Use(cors.New(cors.Config{
		AllowOrigins: origins,
		AllowMethods: []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Content-Type", "Authorization"},
		MaxAge:       12 * time.Hour,
	}))

	// Cuerpos de máximo 64 KB: los formularios del sitio son pequeños.
	r.Use(func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
		c.Next()
	})

	r.GET("/health", func(c *gin.Context) {
		if err := pool.Ping(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"ok": false})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	g := r.Group("/api")
	{
		g.GET("/contenido", api.content)
		g.GET("/hotel", api.hotel)
		g.GET("/habitaciones", api.rooms)
		g.GET("/habitaciones/:id", api.room)
		g.GET("/servicios", api.services)
		g.GET("/ofertas", api.offers)
		g.GET("/disponibilidad", api.availability)

		g.POST("/reservas", api.createReservation)
		g.GET("/reservas/:codigo", api.getReservation)
		g.DELETE("/reservas/:codigo", api.cancelReservation)

		g.POST("/contacto", api.contact)
	}

	// Admin: solo se activa si defines ADMIN_TOKEN. Uso: Authorization: Bearer <token>
	if token := os.Getenv("ADMIN_TOKEN"); token != "" {
		adm := r.Group("/api/admin", func(c *gin.Context) {
			got := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
			if subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
				fail(c, http.StatusUnauthorized, "no autorizado")
				return
			}
			c.Next()
		})
		adm.GET("/reservas", api.adminReservations)
		adm.GET("/mensajes", api.adminMessages)
	}

	return r
}
