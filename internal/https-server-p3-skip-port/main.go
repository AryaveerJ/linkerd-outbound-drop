package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type Response struct {
	Service     string    `json:"service"`
	TraceID     string    `json:"trace_id"`
	Timestamp   time.Time `json:"timestamp"`
	Message     string    `json:"message"`
	Port        string    `json:"port"`
	ProxyStatus string    `json:"proxy_status"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8443"
	}

	serviceName := "https-server-p3-skip-port"

	// Load TLS certificate
	certPath := filepath.Join("certs", "server.crt")
	keyPath := filepath.Join("certs", "server.key")

	cert, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		log.Fatalf("Failed to load certificate: %v", err)
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
	}

	server := &http.Server{
		Addr:      ":" + port,
		TLSConfig: tlsConfig,
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		startTime := time.Now()
		traceID := r.Header.Get("X-Trace-ID")
		if traceID == "" {
			traceID = generateTraceID()
		}

		logJSON(nil, traceID, "Request received")

		response := Response{
			Service:     serviceName,
			TraceID:     traceID,
			Timestamp:   time.Now().UTC(),
			Message:     "HTTPS response sent",
			Port:        port,
			ProxyStatus: "skip-proxy",
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Trace-ID", traceID)
		json.NewEncoder(w).Encode(response)

		latencyMs := time.Since(startTime).Milliseconds()
		logData := map[string]interface{}{
			"latency_ms": latencyMs,
		}
		logJSON(logData, traceID, "Response sent")
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	log.Printf("Starting %s on port %s", serviceName, port)
	if err := server.ListenAndServeTLS("", ""); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func generateTraceID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

func logJSON(data interface{}, traceID, message string) {
	logData := map[string]interface{}{
		"ts":        time.Now().UTC().Format(time.RFC3339),
		"service":   "https-server-p3-skip-port",
		"trace_id":  traceID,
		"msg":       message,
		"data":      data,
	}
	jsonData, _ := json.Marshal(logData)
	fmt.Println(string(jsonData))
}

