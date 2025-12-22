package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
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
		port = "8081"
	}

	serviceName := "http-server-p1-skip-port"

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
			Message:     "HTTP response sent",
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
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func generateTraceID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

func logJSON(data interface{}, traceID, message string) {
	logData := map[string]interface{}{
		"ts":       time.Now().UTC().Format(time.RFC3339),
		"service":  "http-server-p1-skip-port",
		"trace_id": traceID,
		"msg":      message,
		"data":     data,
	}
	jsonData, _ := json.Marshal(logData)
	fmt.Println(string(jsonData))
}
