package coordinator

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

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
	
	// Node management
	api.HandleFunc("/nodes", handlers.ListNodesHandler).Methods("GET")
	api.HandleFunc("/nodes/{nodeId}/status", handlers.GetNodeStatusHandler).Methods("GET")
	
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
	
	// Add middleware for logging
	router.Use(loggingMiddleware)
	router.Use(corsMiddleware)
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

// loggingMiddleware logs HTTP requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		// Create a response writer wrapper to capture status code
		wrapper := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		
		next.ServeHTTP(wrapper, r)
		
		duration := time.Since(start)
		log.Printf("%s %s %d %v %s", r.Method, r.URL.Path, wrapper.statusCode, duration, r.RemoteAddr)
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