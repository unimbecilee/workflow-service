package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/workflow-service/pkg/proto/workflow/v1"
)

type Gateway struct {
	client pb.WorkflowServiceClient
}

// getStringField tries multiple field names and returns the first non-empty value
func getStringField(data map[string]interface{}, names ...string) string {
	for _, name := range names {
		if val, ok := data[name]; ok {
			if str, ok := val.(string); ok && str != "" {
				return str
			}
		}
	}
	return ""
}

func NewGateway(grpcAddr string) (*Gateway, error) {
	conn, err := grpc.Dial(grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return &Gateway{
		client: pb.NewWorkflowServiceClient(conn),
	}, nil
}

func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
}

func (g *Gateway) handleWorkflows(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Check if this is a request for a specific workflow
	path := strings.TrimPrefix(r.URL.Path, "/api/workflows")
	if path != "" && path != "/" {
		code := strings.TrimPrefix(path, "/")
		g.handleWorkflowByCode(w, r, ctx, code)
		return
	}

	switch r.Method {
	case "GET":
		resp, err := g.client.ListWorkflows(ctx, &pb.ListWorkflowsRequest{})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp.Workflows)

	case "POST":
		// First decode into a map to handle both camelCase and snake_case
		var data map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Convert to proto request, handling field name differences
		req := &pb.CreateWorkflowRequest{
			Code:         getStringField(data, "code"),
			Name:         getStringField(data, "name"),
			Type:         getStringField(data, "type"),
			Description:  getStringField(data, "description"),
			InitialPlace: getStringField(data, "initialPlace", "initial_place"),
		}

		resp, err := g.client.CreateWorkflow(ctx, req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Get the created workflow to return full details
		getResp, err := g.client.GetWorkflow(ctx, &pb.GetWorkflowRequest{
			WorkflowCode: req.Code,
			Version:      resp.Version,
		})
		if err != nil {
			// If get fails, return just the ID and version
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]string{
				"id":      resp.WorkflowId,
				"version": resp.Version,
				"code":    req.Code,
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(getResp)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (g *Gateway) handleWorkflowByCode(w http.ResponseWriter, r *http.Request, ctx context.Context, code string) {
	enableCORS(w)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch r.Method {
	case "GET":
		resp, err := g.client.GetWorkflow(ctx, &pb.GetWorkflowRequest{
			WorkflowCode: code,
		})
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)

	case "DELETE":
		_, err := g.client.DeleteWorkflow(ctx, &pb.DeleteWorkflowRequest{
			WorkflowCode: code,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)

	case "PUT":
		var data map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		req := &pb.UpdateWorkflowRequest{
			WorkflowCode: code,
			Name:         getStringField(data, "name"),
			Description:  getStringField(data, "description"),
		}

		_, err := g.client.UpdateWorkflow(ctx, req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Get updated workflow
		getResp, err := g.client.GetWorkflow(ctx, &pb.GetWorkflowRequest{
			WorkflowCode: code,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(getResp)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func getBoolField(data map[string]interface{}, names ...string) bool {
	for _, name := range names {
		if val, ok := data[name]; ok {
			if b, ok := val.(bool); ok {
				return b
			}
		}
	}
	return false
}

func (g *Gateway) handlePlaces(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if r.Method == "POST" {
		var data map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		req := &pb.AddPlaceRequest{
			WorkflowCode: getStringField(data, "workflowCode", "workflow_code"),
			Code:         getStringField(data, "placeCode", "place_code", "code"),
			Name:         getStringField(data, "name"),
			Description:  getStringField(data, "description"),
			Type:         getStringField(data, "placeType", "place_type", "type"),
		}

		_, err := g.client.AddPlace(ctx, req)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"status": "success"})
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func getStringArrayField(data map[string]interface{}, names ...string) []string {
	for _, name := range names {
		if val, ok := data[name]; ok {
			if arr, ok := val.([]interface{}); ok {
				result := make([]string, 0, len(arr))
				for _, item := range arr {
					if str, ok := item.(string); ok {
						result = append(result, str)
					}
				}
				if len(result) > 0 {
					return result
				}
			}
		}
	}
	return []string{}
}

func (g *Gateway) handleTransitions(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if r.Method == "POST" {
		var data map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		fromPlaces := getStringArrayField(data, "fromPlaces", "from_places")
		if len(fromPlaces) == 0 {
			// Fallback to single fromPlace if array not provided
			if fromPlace := getStringField(data, "fromPlace", "from_place"); fromPlace != "" {
				fromPlaces = []string{fromPlace}
			}
		}

		req := &pb.AddTransitionRequest{
			WorkflowCode: getStringField(data, "workflowCode", "workflow_code"),
			Code:         getStringField(data, "transitionCode", "transition_code", "code"),
			Name:         getStringField(data, "name"),
			Description:  getStringField(data, "description"),
			FromPlaces:   fromPlaces,
			ToPlace:      getStringField(data, "toPlace", "to_place"),
		}

		_, err := g.client.AddTransition(ctx, req)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"status": "success"})
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	gateway, err := NewGateway("localhost:50051")
	if err != nil {
		log.Fatal("Failed to connect to gRPC server:", err)
	}

	// Use a custom handler that matches all /api/workflows paths
	http.HandleFunc("/api/workflows/", gateway.handleWorkflows)
	http.HandleFunc("/api/workflows", gateway.handleWorkflows)
	http.HandleFunc("/api/places", gateway.handlePlaces)
	http.HandleFunc("/api/transitions", gateway.handleTransitions)

	log.Println("HTTP Gateway listening on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
