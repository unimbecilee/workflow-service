package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	pb "github.com/yourusername/workflow-service/api/proto/workflow/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type HTTPProxy struct {
	grpcClient pb.WorkflowServiceClient
}

func NewHTTPProxy(grpcAddr string) (*HTTPProxy, error) {
	conn, err := grpc.Dial(grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return &HTTPProxy{
		grpcClient: pb.NewWorkflowServiceClient(conn),
	}, nil
}

func (p *HTTPProxy) handleCORS(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return true
	}
	return false
}

func (p *HTTPProxy) ListWorkflows(w http.ResponseWriter, r *http.Request) {
	if p.handleCORS(w, r) {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := p.grpcClient.ListWorkflows(ctx, &pb.ListWorkflowsRequest{})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp.Workflows)
}

func (p *HTTPProxy) CreateWorkflow(w http.ResponseWriter, r *http.Request) {
	if p.handleCORS(w, r) {
		return
	}

	var req pb.CreateWorkflowRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := p.grpcClient.CreateWorkflow(ctx, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func main() {
	proxy, err := NewHTTPProxy("localhost:50051")
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/workflows", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			proxy.ListWorkflows(w, r)
		case "POST":
			proxy.CreateWorkflow(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	log.Println("HTTP Proxy listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
