package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"encoding/json/v2"
)

// VM represents a virtual machine.
type VM struct {
	ID     string            `json:"id"`
	Name   string            `json:"name"`
	Flavor string            `json:"flavor"`
	Status string            `json:"status"`
	Labels map[string]string `json:"labels"`
}

// CreateVMRequest is the API request payload.
type CreateVMRequest struct {
	Name   string            `json:"name"`
	Flavor string            `json:"flavor"`
	Labels map[string]string `json:"labels,omitempty"`
}

// APIResponse is a generic response envelope.
type APIResponse[T any] struct {
	Data  T      `json:"data"`
	Error string `json:"error,omitempty"`
}

var (
	mu  sync.RWMutex
	vms = []VM{
		{
			ID:     "vm-001",
			Name:   "monitoring-01",
			Flavor: "c2.large",
			Status: "ACTIVE",
			Labels: map[string]string{
				"team": "observability",
			},
		},
	}
)

// writeJSON streams JSON directly to the HTTP response.
func writeJSON(
	w http.ResponseWriter,
	status int,
	value any,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.MarshalWrite(w, value); err != nil {
		log.Printf("failed to write JSON response: %v", err)
	}
}

// GET /vms
func listVMs(w http.ResponseWriter, r *http.Request) {
	mu.RLock()
	defer mu.RUnlock()

	// If vms is nil, v2 marshals it as [].
	writeJSON(w, http.StatusOK, APIResponse[[]VM]{
		Data: vms,
	})
}

// POST /vms
func createVM(w http.ResponseWriter, r *http.Request) {
	var req CreateVMRequest

	// Decode directly from the request body.
	// Reject unknown fields.
	err := json.UnmarshalRead(
		r.Body,
		&req,
		json.RejectUnknownMembers(true),
	)
	if err != nil {
		writeJSON(w, http.StatusBadRequest,
			APIResponse[any]{
				Error: "invalid JSON: " + err.Error(),
			},
		)
		return
	}

	if req.Name == "" || req.Flavor == "" {
		writeJSON(w, http.StatusBadRequest,
			APIResponse[any]{
				Error: "name and flavor are required",
			},
		)
		return
	}

	vm := VM{
		ID:     fmt.Sprintf("vm-%03d", len(vms)+1),
		Name:   req.Name,
		Flavor: req.Flavor,
		Status: "BUILD",
		Labels: req.Labels,
	}

	mu.Lock()
	vms = append(vms, vm)
	mu.Unlock()

	writeJSON(w, http.StatusCreated,
		APIResponse[VM]{
			Data: vm,
		},
	)
}

func main() {
	http.HandleFunc("GET /vms", listVMs)
	http.HandleFunc("POST /vms", createVM)

	log.Println("VM API listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

