package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "client/generated"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	serverServiceURL := os.Getenv("SERVER_SERVICE_URL")
	if serverServiceURL == "" {
		log.Fatal("SERVER_SERVICE_URL environment variable is required")
	}

	serviceName := "client"

	// Create gRPC connection to server
	grpcConn, err := grpc.NewClient(serverServiceURL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to server: %v", err)
	}
	defer grpcConn.Close()

	grpcClient := pb.NewServerServiceClient(grpcConn)

	http.HandleFunc("/trigger", func(w http.ResponseWriter, r *http.Request) {
		startTime := time.Now()
		traceID := generateTraceID()

		logJSON(nil, traceID, "Request received")

		// Create gRPC request
		grpcReq := &pb.Request{
			TraceId: traceID,
			Message: "request from client",
		}

		// Call server service
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		grpcResp, err := grpcClient.ProcessRequest(ctx, grpcReq)
		if err != nil {
			logJSON(map[string]interface{}{"error": err.Error()}, traceID, "Error calling server")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error":     err.Error(),
				"trace_id":  traceID,
				"service":   serviceName,
			})
			return
		}

		latencyMs := time.Since(startTime).Milliseconds()

		response := map[string]interface{}{
			"service":   serviceName,
			"trace_id":  traceID,
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"message":   "Client response sent",
			"server_response": grpcResp,
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Trace-ID", traceID)
		json.NewEncoder(w).Encode(response)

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
		"ts":        time.Now().UTC().Format(time.RFC3339),
		"service":   "client",
		"trace_id":  traceID,
		"msg":       message,
		"data":      data,
	}
	jsonData, _ := json.Marshal(logData)
	fmt.Println(string(jsonData))
}

