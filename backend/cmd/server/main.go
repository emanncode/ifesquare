package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"

	"github.com/emanncode/ifesquare/backend/internal/analytics"
	"github.com/emanncode/ifesquare/backend/internal/audit_log"
	"github.com/emanncode/ifesquare/backend/internal/auth"
	"github.com/emanncode/ifesquare/backend/internal/db"
	"github.com/emanncode/ifesquare/backend/internal/history"
	"github.com/emanncode/ifesquare/backend/internal/investigator"
	"github.com/emanncode/ifesquare/backend/internal/ledger"
	"github.com/emanncode/ifesquare/backend/internal/products"
	"github.com/emanncode/ifesquare/backend/internal/users"
)

func main() {
	email := flag.String("create-user", "", "email for the new user (password prompted on stdin)")
	resetEmail := flag.String("reset-password", "", "email whose password to reset (new password prompted on stdin)")
	logoutAll := flag.Bool("logout-all", false, "invalidate every active session and exit")
	flag.Parse()

	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
	}

	if dsn := os.Getenv("SENTRY_DSN"); dsn != "" {
		if err := sentry.Init(sentry.ClientOptions{
			Dsn:         dsn,
			Environment: os.Getenv("APP_ENV"),
		}); err != nil {
			log.Printf("sentry init: %v", err)
		}
		defer sentry.Flush(2 * time.Second)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET environment variable is required")
	}
	auth.SetJWTSecret(jwtSecret)

	tursoURL := os.Getenv("TURSO_DATABASE_URL")
	if tursoURL != "" {
		authToken := os.Getenv("TURSO_AUTH_TOKEN")
		if err := db.InitTurso(tursoURL, authToken); err != nil {
			log.Fatalf("failed to init turso db: %v", err)
		}
	} else {
		dbPath := os.Getenv("DB_PATH")
		if dbPath == "" {
			dbPath = "./ifesquare.db"
		}
		if err := db.Init(dbPath); err != nil {
			log.Fatalf("failed to init db: %v", err)
		}
	}
	defer db.Close()

	lowStockDefault := 10
	if v := os.Getenv("LOW_STOCK_DEFAULT_THRESHOLD"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			lowStockDefault = n
		}
	}
	ledger.SetDefaultThreshold(lowStockDefault)

	// Launch background auto-close worker
	ledger.StartAutoCloseWorker()

	// Pre-load cache is now per-user and happens on first request via handlers.
	// The global cache preload was removed because there is no user context at startup.

	// Keep Turso connection warm — ping every 30s to prevent cold starts
	if tursoURL != "" {
		go func() {
			for {
				time.Sleep(30 * time.Second)
				db.DB.Exec("SELECT 1")
			}
		}()
	}

	if *email != "" {
		fmt.Print("Password: ")
		password, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			log.Fatalf("read password: %v", err)
		}
		password = strings.TrimSpace(password)
		if password == "" {
			log.Fatal("password cannot be empty")
		}
		hash, err := auth.HashPassword(password)
		if err != nil {
			log.Fatalf("hash password: %v", err)
		}
		if _, err := db.DB.Exec("INSERT INTO users (email, password_hash) VALUES (?, ?)", *email, hash); err != nil {
			log.Fatalf("create user: %v", err)
		}
		log.Printf("user %s created", *email)
		return
	}

	if *resetEmail != "" {
		var exists int
		if err := db.DB.QueryRow("SELECT COUNT(*) FROM users WHERE email = ?", *resetEmail).Scan(&exists); err != nil || exists == 0 {
			log.Fatalf("user %s not found", *resetEmail)
		}
		fmt.Print("New password: ")
		password, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			log.Fatalf("read password: %v", err)
		}
		password = strings.TrimSpace(password)
		if password == "" {
			log.Fatal("password cannot be empty")
		}
		hash, err := auth.HashPassword(password)
		if err != nil {
			log.Fatalf("hash password: %v", err)
		}
		if _, err := db.DB.Exec("UPDATE users SET password_hash = ? WHERE email = ?", hash, *resetEmail); err != nil {
			log.Fatalf("reset password: %v", err)
		}
		log.Printf("password reset for %s", *resetEmail)
		return
	}

	if *logoutAll {
		if err := auth.RevokeAllSessions(); err != nil {
			log.Fatalf("failed to logout all sessions: %v", err)
		}
		log.Println("all sessions revoked — users must sign in again")
		return
	}

	r := chi.NewRouter()

	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Compress(5))
	r.Use(chimw.Timeout(60 * time.Second))
	allowedOrigin := os.Getenv("ALLOWED_ORIGIN")
	origins := []string{"http://localhost:5173", "http://localhost:4173", "http://localhost:3000"}
	if allowedOrigin != "" {
		origins = append(origins, allowedOrigin)
	}
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   origins,
		AllowedMethods:   []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		now := db.GetNow()
		resp := fmt.Sprintf(`{"status":"ok","business_date":"%s","server_time":"%s","timezone":"%s"}`,
			db.GetToday(), now.Format(time.RFC3339), db.GetLocation().String())
		w.Write([]byte(resp))
	})

	r.Route("/api/auth", func(r chi.Router) {
		r.Post("/login", auth.Login)
		r.Post("/register", auth.Register)
		r.Post("/logout", auth.Logout)
		r.With(auth.Middleware).Get("/me", auth.Me)
		r.With(auth.Middleware).Patch("/me", auth.UpdateMe)
		r.With(auth.Middleware).Post("/change-password", auth.ChangePassword)
	})

	r.Group(func(r chi.Router) {
		r.Use(auth.Middleware)

		r.Route("/api/products", func(r chi.Router) {
			r.Get("/", products.ListHandler)
			r.Get("/archived", products.ListArchivedHandler)
			r.Get("/template", products.TemplateHandler)
			r.With(auth.RequireRole("owner")).Post("/", products.CreateHandler)
			r.With(auth.RequireRole("owner")).Post("/import", products.ImportHandler)
			r.With(auth.RequireRole("owner")).Post("/archive-bulk", products.ArchiveBulkHandler)
			r.With(auth.RequireRole("owner")).Delete("/all", products.DeleteAllHandler)
			r.With(auth.RequireRole("owner")).Patch("/{id}", products.UpdateHandler)
			r.With(auth.RequireRole("owner")).Delete("/{id}", products.DeleteHandler)
			r.With(auth.RequireRole("owner")).Post("/{id}/restore", products.RestoreHandler)
		})

		r.Route("/api/ledger", func(r chi.Router) {
			r.Get("/today", ledger.TodayHandler)
			r.Patch("/today/{productId}", ledger.UpdateTodayEntryHandler)
			r.With(auth.RequireRole("owner")).Post("/close", ledger.CloseHandler)
			r.With(auth.RequireRole("owner")).Post("/sync-from-last-closed", ledger.SyncFromLastClosedHandler)
			r.With(auth.RequireRole("owner")).Patch("/{date}/{productId}", ledger.UpdateEntryHandler)
			r.With(auth.RequireRole("owner")).Post("/send-summary", ledger.SendSummaryHandler)
		})

		r.Route("/api/history", func(r chi.Router) {
			r.With(auth.RequireRole("owner")).Get("/", history.ListHandler)
			r.With(auth.RequireRole("owner")).Get("/{date}/export", history.ExportCSVHandler)
			r.With(auth.RequireRole("owner")).Get("/{date}", history.GetByDateHandler)
		})

		r.With(auth.RequireRole("owner")).Get("/api/analytics/monthly-comparison", analytics.MonthlyComparisonHandler)
		registerInvestigatorRoute(r)

		r.Route("/api/users", func(r chi.Router) {
			r.Use(auth.RequireRole("owner"))
			r.Get("/", users.ListHandler)
			r.Post("/", users.CreateHandler)
			r.Patch("/{id}", users.UpdateHandler)
		})

		r.With(auth.RequireRole("owner")).Get("/api/audit-log", audit_log.ListHandler)
	})

	staticDir := os.Getenv("STATIC_DIR")
	if staticDir == "" {
		staticDir = "../frontend/dist"
	}

	absStatic, err := filepath.Abs(staticDir)
	if err == nil {
		if info, err := os.Stat(absStatic); err == nil && info.IsDir() {
			fs := http.FileServer(http.Dir(absStatic))
			r.Get("/*", func(w http.ResponseWriter, r *http.Request) {
				path := r.URL.Path
				fullPath := filepath.Join(absStatic, path)

				if info, err := os.Stat(fullPath); err == nil && !info.IsDir() {
					fs.ServeHTTP(w, r)
					return
				}

				indexPath := filepath.Join(absStatic, "index.html")
				if _, err := os.Stat(indexPath); err == nil {
					http.ServeFile(w, r, indexPath)
				} else {
					fs.ServeHTTP(w, r)
				}
			})
		} else {
			log.Printf("static directory %s not found, API-only mode", absStatic)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("listening on :%s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func registerInvestigatorRoute(r chi.Router) {
	r.With(auth.RequireRole("owner")).Post("/api/investigator/analyze", investigator.AnalyzeHandler)
}
