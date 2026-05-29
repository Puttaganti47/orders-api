package main

import (
	"errors"
	"strconv"
	"sync"
)

// errNotFound is returned when an order ID does not exist.
var errNotFound = errors.New("order not found")

// Store is a thread-safe in-memory collection of orders.
// A real deployment would swap this for a database, but the
// interface (Create/Get/Update/Delete/List) would stay the same.
type Store struct {
	mu     sync.RWMutex
	orders map[string]Order
	nextID int
}

// NewStore returns an empty, ready-to-use Store.
func NewStore() *Store {
	return &Store{
		orders: make(map[string]Order),
		nextID: 1,
	}
}

// Create assigns a new ID, stores the order, and returns it.
func (s *Store) Create(o Order) Order {
	s.mu.Lock()
	defer s.mu.Unlock()

	o.ID = strconv.Itoa(s.nextID)
	s.nextID++
	s.orders[o.ID] = o
	return o
}

// Get returns the order with the given ID, or errNotFound.
func (s *Store) Get(id string) (Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	o, ok := s.orders[id]
	if !ok {
		return Order{}, errNotFound
	}
	return o, nil
}

// Update replaces an existing order, preserving its ID.
func (s *Store) Update(id string, o Order) (Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.orders[id]; !ok {
		return Order{}, errNotFound
	}
	o.ID = id
	s.orders[id] = o
	return o, nil
}

// Delete removes an order by ID.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.orders[id]; !ok {
		return errNotFound
	}
	delete(s.orders, id)
	return nil
}

// List returns all orders. If statusFilter is non-empty, only orders
// with a matching status are returned.
func (s *Store) List(statusFilter Status) []Order {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Order, 0, len(s.orders))
	for _, o := range s.orders {
		if statusFilter == "" || o.Status == statusFilter {
			result = append(result, o)
		}
	}
	return result
}
