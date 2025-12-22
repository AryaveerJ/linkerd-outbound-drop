package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"

	pb "server/generated"
	pbgrpc "server/generated/grpc"
)

type server struct {
	pb.UnimplementedServerServiceServer
	serviceName      string
	port             string
	httpClient       *http.Client
	httpsClient      *http.Client
	httpServerP1URL  string
	httpServerP2URL  string
	httpsServerP3URL string
	httpsServerP4URL string
	grpcServerP5URL  string
	grpcServerP6URL  string
	grpcConnP5       *grpc.ClientConn
	grpcConnP6       *grpc.ClientConn
	grpcClientP5     pbgrpc.GrpcServiceClient
	grpcClientP6     pbgrpc.GrpcServiceClient
}

func (s *server) ProcessRequest(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	startTime := time.Now()
	traceID := req.TraceId
	if traceID == "" {
		traceID = generateTraceID()
	}

	logJSON(nil, traceID, "Request received")

	var wg sync.WaitGroup
	responses := make([]*pb.DownstreamResponse, 6)
	mu := sync.Mutex{}

	// HTTP P1 (skip proxy)
	wg.Add(1)
	go func() {
		defer wg.Done()
		req, _ := http.NewRequest("GET", s.httpServerP1URL, nil)
		req.Header.Set("X-Trace-ID", traceID)
		resp, err := s.httpClient.Do(req)
		mu.Lock()
		if err != nil {
			responses[0] = &pb.DownstreamResponse{
				Service: "http-server-p1-skip-port",
				Status:  "error",
				Error:   err.Error(),
			}
		} else {
			resp.Body.Close()
			responses[0] = &pb.DownstreamResponse{
				Service: "http-server-p1-skip-port",
				Status:  "success",
			}
		}
		mu.Unlock()
	}()

	// HTTP P2 (proxied)
	wg.Add(1)
	go func() {
		defer wg.Done()
		req, _ := http.NewRequest("GET", s.httpServerP2URL, nil)
		req.Header.Set("X-Trace-ID", traceID)
		resp, err := s.httpClient.Do(req)
		mu.Lock()
		if err != nil {
			responses[1] = &pb.DownstreamResponse{
				Service: "http-server-p2-proxy-port",
				Status:  "error",
				Error:   err.Error(),
			}
		} else {
			resp.Body.Close()
			responses[1] = &pb.DownstreamResponse{
				Service: "http-server-p2-proxy-port",
				Status:  "success",
			}
		}
		mu.Unlock()
	}()

	// HTTPS P3 (skip proxy)
	wg.Add(1)
	go func() {
		defer wg.Done()
		req, _ := http.NewRequest("GET", s.httpsServerP3URL, nil)
		req.Header.Set("X-Trace-ID", traceID)
		resp, err := s.httpsClient.Do(req)
		mu.Lock()
		if err != nil {
			responses[2] = &pb.DownstreamResponse{
				Service: "https-server-p3-skip-port",
				Status:  "error",
				Error:   err.Error(),
			}
		} else {
			resp.Body.Close()
			responses[2] = &pb.DownstreamResponse{
				Service: "https-server-p3-skip-port",
				Status:  "success",
			}
		}
		mu.Unlock()
	}()

	// HTTPS P4 (proxied)
	wg.Add(1)
	go func() {
		defer wg.Done()
		req, _ := http.NewRequest("GET", s.httpsServerP4URL, nil)
		req.Header.Set("X-Trace-ID", traceID)
		resp, err := s.httpsClient.Do(req)
		mu.Lock()
		if err != nil {
			responses[3] = &pb.DownstreamResponse{
				Service: "https-server-p4-proxy-port",
				Status:  "error",
				Error:   err.Error(),
			}
		} else {
			resp.Body.Close()
			responses[3] = &pb.DownstreamResponse{
				Service: "https-server-p4-proxy-port",
				Status:  "success",
			}
		}
		mu.Unlock()
	}()

	// gRPC P5 (skip proxy)
	wg.Add(1)
	go func() {
		defer wg.Done()
		grpcReq := &pbgrpc.Request{
			TraceId: traceID,
			Message: "request from server",
		}
		_, err := s.grpcClientP5.ProcessRequest(ctx, grpcReq)
		mu.Lock()
		if err != nil {
			responses[4] = &pb.DownstreamResponse{
				Service: "grpc-server-p5-skip-port",
				Status:  "error",
				Error:   err.Error(),
			}
		} else {
			responses[4] = &pb.DownstreamResponse{
				Service: "grpc-server-p5-skip-port",
				Status:  "success",
			}
		}
		mu.Unlock()
	}()

	// gRPC P6 (proxied)
	wg.Add(1)
	go func() {
		defer wg.Done()
		grpcReq := &pbgrpc.Request{
			TraceId: traceID,
			Message: "request from server",
		}
		_, err := s.grpcClientP6.ProcessRequest(ctx, grpcReq)
		mu.Lock()
		if err != nil {
			responses[5] = &pb.DownstreamResponse{
				Service: "grpc-server-p6-proxy-port",
				Status:  "error",
				Error:   err.Error(),
			}
		} else {
			responses[5] = &pb.DownstreamResponse{
				Service: "grpc-server-p6-proxy-port",
				Status:  "success",
			}
		}
		mu.Unlock()
	}()

	wg.Wait()

	latencyMs := time.Since(startTime).Milliseconds()

	response := &pb.Response{
		Service:             s.serviceName,
		TraceId:             traceID,
		Timestamp:           time.Now().UTC().Format(time.RFC3339),
		Message:             "Server response sent",
		DownstreamResponses: responses,
	}

	logData := map[string]interface{}{
		"latency_ms":           latencyMs,
		"downstream_responses": responses,
	}
	logJSON(logData, traceID, "Response sent")

	return response, nil
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "9090"
	}

	serviceName := "server"

	// Get downstream service URLs from environment
	httpServerP1URL := os.Getenv("HTTP_SERVER_P1_URL")
	httpServerP2URL := os.Getenv("HTTP_SERVER_P2_URL")
	httpsServerP3URL := os.Getenv("HTTPS_SERVER_P3_URL")
	httpsServerP4URL := os.Getenv("HTTPS_SERVER_P4_URL")
	grpcServerP5URL := os.Getenv("GRPC_SERVER_P5_URL")
	grpcServerP6URL := os.Getenv("GRPC_SERVER_P6_URL")

	// Create HTTP client
	httpClient := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:      100,
			IdleConnTimeout:   90 * time.Second,
			DisableKeepAlives: false,
		},
	}

	// Create HTTPS client with insecure TLS (for self-signed certs)
	httpsClient := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
			MaxIdleConns:      100,
			IdleConnTimeout:   90 * time.Second,
			DisableKeepAlives: false,
		},
	}

	// Create gRPC connections
	grpcConnP5, err := grpc.NewClient(grpcServerP5URL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to grpc-server-p5: %v", err)
	}
	defer grpcConnP5.Close()

	grpcConnP6, err := grpc.NewClient(grpcServerP6URL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to grpc-server-p6: %v", err)
	}
	defer grpcConnP6.Close()

	grpcClientP5 := pbgrpc.NewGrpcServiceClient(grpcConnP5)
	grpcClientP6 := pbgrpc.NewGrpcServiceClient(grpcConnP6)

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterServerServiceServer(s, &server{
		serviceName:      serviceName,
		port:             port,
		httpClient:       httpClient,
		httpsClient:      httpsClient,
		httpServerP1URL:  httpServerP1URL,
		httpServerP2URL:  httpServerP2URL,
		httpsServerP3URL: httpsServerP3URL,
		httpsServerP4URL: httpsServerP4URL,
		grpcServerP5URL:  grpcServerP5URL,
		grpcServerP6URL:  grpcServerP6URL,
		grpcConnP5:       grpcConnP5,
		grpcConnP6:       grpcConnP6,
		grpcClientP5:     grpcClientP5,
		grpcClientP6:     grpcClientP6,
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
		"ts":       time.Now().UTC().Format(time.RFC3339),
		"service":  "server",
		"trace_id": traceID,
		"msg":      message,
		"data":     data,
	}
	jsonData, _ := json.Marshal(logData)
	fmt.Println(string(jsonData))
}
