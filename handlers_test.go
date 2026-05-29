package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestCreateOrder verifies that a valid POST /orders request creates an
// order and returns 201 with the persisted body.
func TestCreateOrder(t *testing.T) {
	h := NewHandler(NewStore())

	body := []byte(`{
		"client_name": "Acme Corp",
		"project_type": "Control Room Console",
		"status": "Pending",
		"delivery_date": "2026-09-01"
	}`)

	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	h.CreateOrder(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	var got Order
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}
	if got.ID == "" {
		t.Error("expected a generated ID, got empty string")
	}
	if got.ClientName != "Acme Corp" {
		t.Errorf("expected client_name 'Acme Corp', got %q", got.ClientName)
	}
}

// TestCreateOrderValidation verifies that an invalid body returns 400
// with validation details.
func TestCreateOrderValidation(t *testing.T) {
	h := NewHandler(NewStore())

	// Missing client_name and an invalid status.
	body := []byte(`{"project_type": "X", "status": "Unknown", "delivery_date": "2026-09-01"}`)

	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	h.CreateOrder(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	var resp errorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("could not decode error response: %v", err)
	}
	if len(resp.Details) == 0 {
		t.Error("expected validation details, got none")
	}
}

// TestStoreCRUD exercises the in-memory store directly.
func TestStoreCRUD(t *testing.T) {
	s := NewStore()

	created := s.Create(Order{
		ClientName:   "Beta LLC",
		ProjectType:  "Rack Enclosure",
		Status:       StatusInProgress,
		DeliveryDate: "2026-10-15",
	})
	if created.ID == "" {
		t.Fatal("expected non-empty ID after Create")
	}

	got, err := s.Get(created.ID)
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if got.ClientName != "Beta LLC" {
		t.Errorf("expected 'Beta LLC', got %q", got.ClientName)
	}

	if err := s.Delete(created.ID); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}
	if _, err := s.Get(created.ID); err == nil {
		t.Error("expected error after deleting order, got nil")
	}
}
