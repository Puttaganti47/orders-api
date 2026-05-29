package main

import (
	"fmt"
	"strings"
	"time"
)

// Status is the order status enum.
type Status string

const (
	StatusPending    Status = "Pending"
	StatusInProgress Status = "In Progress"
	StatusCompleted  Status = "Completed"
)

// validStatuses lists every allowed Status value.
var validStatuses = map[Status]bool{
	StatusPending:    true,
	StatusInProgress: true,
	StatusCompleted:  true,
}

// dateLayout is the expected delivery date format (YYYY-MM-DD).
const dateLayout = "2006-01-02"

// Order represents a single project order.
type Order struct {
	ID           string `json:"id"`
	ClientName   string `json:"client_name"`
	ProjectType  string `json:"project_type"`
	Status       Status `json:"status"`
	DeliveryDate string `json:"delivery_date"` // formatted as YYYY-MM-DD
}

// validate checks that the order's fields are present and well-formed.
// It returns a slice of human-readable error messages; an empty slice
// means the order is valid.
func (o Order) validate() []string {
	var errs []string

	if strings.TrimSpace(o.ClientName) == "" {
		errs = append(errs, "client_name is required")
	}
	if strings.TrimSpace(o.ProjectType) == "" {
		errs = append(errs, "project_type is required")
	}
	if !validStatuses[o.Status] {
		errs = append(errs, fmt.Sprintf(
			"status must be one of: %s, %s, %s",
			StatusPending, StatusInProgress, StatusCompleted,
		))
	}
	if strings.TrimSpace(o.DeliveryDate) == "" {
		errs = append(errs, "delivery_date is required")
	} else if _, err := time.Parse(dateLayout, o.DeliveryDate); err != nil {
		errs = append(errs, "delivery_date must be a valid date in YYYY-MM-DD format")
	}

	return errs
}
