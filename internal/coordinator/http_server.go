package coordinator

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"distributed-backup-recovery/internal/logging"
	"distributed-backup-recovery/internal/metrics"
	"github.com/gorilla/mux"
)

// HTTPServer wraps the HTTP server for the coordinator REST API
type HTTPServer struct {
	server   *http.Server
	handlers *HTTPHandlers
	service  *Service
}

// NewHTTPServer creates a new HTTP server instance
func NewHTTPServer(service *Service, address string, port int) *HTTPServer {
	handlers := NewHTTPHandlers(service)
	
	router := mux.NewRouter()
	
	// Setup routes
	setupRoutes(router, handlers)
	
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", address, port),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	
	return &HTTPServer{
		server:   server,
		handlers: handlers,
		service:  service,
	}
}

// setupRoutes configures all HTTP routes
func setupRoutes(router *mux.Router, handlers *HTTPHandlers) {
	// API prefix
	api := router.PathPrefix("/api/v1").Subrouter()
	
	// File operations
	api.HandleFunc("/upload", handlers.UploadFileHandler).Methods("POST", "OPTIONS")
	api.HandleFunc("/download/{filename}", handlers.DownloadFileHandler).Methods("GET")
	api.HandleFunc("/files", handlers.ListFilesHandler).Methods("GET")
	
	// File versioning
	api.HandleFunc("/files/{filename}/versions", handlers.GetFileVersionsHandler).Methods("GET")
	api.HandleFunc("/download/{filename}/version/{version}", handlers.DownloadFileVersionHandler).Methods("GET")
	api.HandleFunc("/files/{filename}/cleanup-versions", handlers.CleanupVersionsHandler).Methods("POST")
	api.HandleFunc("/files/cleanup-versions", handlers.CleanupAllVersionsHandler).Methods("POST")
	
	// Health check
	api.HandleFunc("/health", handlers.HealthCheckHandler).Methods("GET")
	
	// System status
	api.HandleFunc("/status", handlers.SystemStatusHandler).Methods("GET")
	
	// Metrics endpoint
	api.HandleFunc("/metrics", handlers.MetricsHandler).Methods("GET")
	
	// Node management
	api.HandleFunc("/nodes", handlers.ListNodesHandler).Methods("GET")
	api.HandleFunc("/nodes", handlers.RegisterNodeHandler).Methods("POST")
	api.HandleFunc("/nodes/{nodeId}/status", handlers.GetNodeStatusHandler).Methods("GET")
	api.HandleFunc("/nodes/{nodeId}/heartbeat", handlers.NodeHeartbeatHandler).Methods("POST")
	api.HandleFunc("/nodes/{nodeId}", handlers.UnregisterNodeHandler).Methods("DELETE")
	
	// Recovery and maintenance operations
	maintenance := api.PathPrefix("/maintenance").Subrouter()
	maintenance.HandleFunc("/check-consistency", handlers.CheckConsistencyHandler).Methods("GET")
	maintenance.HandleFunc("/replicate", handlers.ReplicateUnderReplicatedHandler).Methods("POST")
	maintenance.HandleFunc("/replicate-files", handlers.ManualReReplicationHandler).Methods("POST")
	maintenance.HandleFunc("/cleanup-orphaned", handlers.CleanupOrphanedReplicasHandler).Methods("POST")
	maintenance.HandleFunc("/cleanup-corrupted", handlers.CleanupCorruptedReplicasHandler).Methods("POST")
	maintenance.HandleFunc("/target-replicas", handlers.SetTargetReplicasHandler).Methods("POST")
	maintenance.HandleFunc("/target-replicas", handlers.GetTargetReplicasHandler).Methods("GET")
	
	// Auto-recovery operations
	autoRecovery := maintenance.PathPrefix("/auto-recovery").Subrouter()
	autoRecovery.HandleFunc("/config", handlers.GetAutoRecoveryConfigHandler).Methods("GET")
	autoRecovery.HandleFunc("/config", handlers.SetAutoRecoveryConfigHandler).Methods("POST")
	autoRecovery.HandleFunc("/start", handlers.StartAutoRecoveryHandler).Methods("POST")
	autoRecovery.HandleFunc("/stop", handlers.StopAutoRecoveryHandler).Methods("POST")
	autoRecovery.HandleFunc("/trigger", handlers.TriggerImmediateRecoveryHandler).Methods("POST")
	
	// Dashboard routes
	setupDashboardRoutes(router, handlers)
	
	// Add middleware for logging
	router.Use(loggingMiddleware)
	router.Use(corsMiddleware)
}

// setupDashboardRoutes configures dashboard routes
func setupDashboardRoutes(router *mux.Router, handlers *HTTPHandlers) {
	// Serve Next.js static files
	fs := http.FileServer(http.Dir("./web/out/"))
	router.PathPrefix("/dashboard/").Handler(http.StripPrefix("/dashboard/", fs))
	
	// Redirect root to dashboard
	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/dashboard/", http.StatusFound)
	}).Methods("GET")
}

// Start starts the HTTP server
func (s *HTTPServer) Start() error {
	log.Printf("Starting HTTP server on %s", s.server.Addr)
	
	go func() {
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server failed to start: %v", err)
		}
	}()
	
	return nil
}

// Stop gracefully stops the HTTP server
func (s *HTTPServer) Stop(ctx context.Context) error {
	log.Println("Shutting down HTTP server...")
	return s.server.Shutdown(ctx)
}

// loggingMiddleware logs HTTP requests with structured logging and metrics
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		// Generate correlation ID for this request
		correlationID := logging.NewCorrelationID()
		ctx := logging.WithCorrelationID(r.Context(), correlationID)
		r = r.WithContext(ctx)
		
		// Add correlation ID to response headers
		w.Header().Set("X-Correlation-ID", correlationID)
		
		// Create a response writer wrapper to capture status code
		wrapper := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		
		// Log request start
		logging.CoordinatorLogger.Info(ctx, "HTTP request started", map[string]interface{}{
			"operation":    "http_request",
			"method":       r.Method,
			"path":         r.URL.Path,
			"remote_addr":  r.RemoteAddr,
			"user_agent":   r.Header.Get("User-Agent"),
		})
		
		next.ServeHTTP(wrapper, r)
		
		duration := time.Since(start)
		
		// Update metrics
		m := metrics.GetMetrics()
		m.IncrementRequest(r.Method, wrapper.statusCode)
		
		// Log request completion
		logLevel := logging.INFO
		if wrapper.statusCode >= 400 {
			logLevel = logging.ERROR
		}
		
		if logLevel == logging.ERROR {
			logging.CoordinatorLogger.Error(ctx, "HTTP request completed", map[string]interface{}{
				"operation":   "http_request",
				"method":      r.Method,
				"path":        r.URL.Path,
				"status_code": wrapper.statusCode,
				"duration":    duration,
				"remote_addr": r.RemoteAddr,
			})
		} else {
			logging.CoordinatorLogger.Info(ctx, "HTTP request completed", map[string]interface{}{
				"operation":   "http_request",
				"method":      r.Method,
				"path":        r.URL.Path,
				"status_code": wrapper.statusCode,
				"duration":    duration,
				"remote_addr": r.RemoteAddr,
			})
		}
	})
}

// corsMiddleware adds CORS headers
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}