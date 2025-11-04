package main

import "fmt"

// MemoryStore stocke les contacts en mémoire (map).
type MemoryStore struct {
	contacts map[int]*Contact
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		contacts: make(map[int]*Contact),
	}
}

// Add implémente Storer.Add
func (m *MemoryStore) Add(c *Contact) error {
	if _, exists := m.contacts[c.ID]; exists {
		return fmt.Errorf("un contact avec l'ID %d existe déjà", c.ID)
	}
	m.contacts[c.ID] = c
	return nil
}

// GetAll implémente Storer.GetAll
func (m *MemoryStore) GetAll() ([]*Contact, error) {
	result := make([]*Contact, 0, len(m.contacts))
	for _, c := range m.contacts {
		result = append(result, c)
	}
	return result, nil
}

// GetByID implémente Storer.GetByID
func (m *MemoryStore) GetByID(id int) (*Contact, error) {
	c, ok := m.contacts[id]
	if !ok {
		return nil, fmt.Errorf("aucun contact avec l'ID %d", id)
	}
	return c, nil
}

// Delete implémente Storer.Delete
func (m *MemoryStore) Delete(id int) error {
	if _, ok := m.contacts[id]; !ok {
		return fmt.Errorf("aucun contact avec l'ID %d", id)
	}
	delete(m.contacts, id)
	return nil
}
