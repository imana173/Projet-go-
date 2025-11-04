package main

// Storer décrit ce qu'un "stockage de contacts" doit savoir faire.
// Peu importe COMMENT c'est stocké (mémoire, fichier, base de données...).
type Storer interface {
	Add(c *Contact) error
	GetAll() ([]*Contact, error)
	GetByID(id int) (*Contact, error)
	Delete(id int) error
}
