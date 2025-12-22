package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"

	pb "grpc-server-p6-proxy-port/generated"
)

type server struct {
	pb.UnimplementedGrpcServiceServer
	serviceName string
	port        string
}

func (s *server) ProcessRequest(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	startTime := time.Now()
	traceID := req.TraceId
	if traceID == "" {
		traceID = generateTraceID()
	}

	logJSON(nil, traceID, "Request received")

	latencyMs := time.Since(startTime).Milliseconds()

	response := &pb.Response{
		Service:     s.serviceName,
		TraceId:     traceID,
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
		Message:     "gRPC response sent",
		Port:        s.port,
		ProxyStatus: "proxied",
	}

	logData := map[string]interface{}{
		"latency_ms": latencyMs,
	}
	logJSON(logData, traceID, "Response sent")

	return response, nil
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "9092"
	}

	serviceName := "grpc-server-p6-proxy-port"

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterGrpcServiceServer(s, &server{
		serviceName: serviceName,
		port:        port,
	})

	// Register health service
	healthServer := health.NewServer()
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	grpc_health_v1.RegisterHealthServer(s, healthServer)

	log.Printf("Starting %s on port %s", serviceName, port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

func generateTraceID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

func logJSON(data interface{}, traceID, message string) {
	logData := map[string]interface{}{
		"ts":        time.Now().UTC().Format(time.RFC3339),
		"service":   "grpc-server-p6-proxy-port",
		"trace_id":  traceID,
		"msg":       message,
		"data":      data,
	}
	jsonData, _ := json.Marshal(logData)
	fmt.Println(string(jsonData))
}

