package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Contact représente un contact du mini-CRM.
type Contact struct {
	ID    int
	Name  string
	Email string
}

// NewContact est un constructeur qui valide les données
// et retourne un pointeur vers Contact.
func NewContact(id int, name, email string) (*Contact, error) {
	if id <= 0 {
		return nil, fmt.Errorf("l'ID doit être strictement positif")
	}
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("le nom est obligatoire")
	}
	if strings.TrimSpace(email) == "" || !strings.Contains(email, "@") {
		return nil, fmt.Errorf("email invalide")
	}

	return &Contact{
		ID:    id,
		Name:  name,
		Email: email,
	}, nil
}

// Display affiche un contact (méthode sur Contact).
func (c *Contact) Display() {
	fmt.Printf("ID: %d | Nom: %s | Email: %s\n", c.ID, c.Name, c.Email)
}

// Update met à jour les infos d'un contact (méthode sur Contact).
func (c *Contact) Update(newName, newEmail string) {
	if strings.TrimSpace(newName) != "" {
		c.Name = newName
	}
	if strings.TrimSpace(newEmail) != "" {
		c.Email = newEmail
	}
}

// contacts stocke les contacts en mémoire (clé = ID, valeur = *Contact).
var contacts = make(map[int]*Contact)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("=== Mini-CRM (v2) ===")
		fmt.Println("1) Ajouter un contact")
		fmt.Println("2) Lister les contacts")
		fmt.Println("3) Supprimer un contact")
		fmt.Println("4) Mettre à jour un contact")
		fmt.Println("5) Quitter")
		fmt.Print("Votre choix : ")

		choiceStr, _ := reader.ReadString('\n')
		choiceStr = strings.TrimSpace(choiceStr)

		switch choiceStr {
		case "1":
			addContact(reader)
		case "2":
			listContacts()
		case "3":
			deleteContact(reader)
		case "4":
			updateContact(reader)
		case "5":
			fmt.Println("Au revoir 👋")
			return
		default:
			fmt.Println("Choix invalide, réessayez.\n")
		}
	}
}

// addContact crée un Contact avec NewContact et l'ajoute à la map.
func addContact(reader *bufio.Reader) {
	fmt.Print("ID : ")
	idStr, _ := reader.ReadString('\n')
	idStr = strings.TrimSpace(idStr)
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("❌ ID invalide (doit être un nombre)")
		return
	}

	if _, ok := contacts[id]; ok {
		fmt.Println("⚠️ Un contact avec cet ID existe déjà.")
		return
	}

	fmt.Print("Nom : ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	fmt.Print("Email : ")
	email, _ := reader.ReadString('\n')
	email = strings.TrimSpace(email)

	c, err := NewContact(id, name, email)
	if err != nil {
		fmt.Println("❌ Erreur lors de la création du contact :", err)
		return
	}

	contacts[id] = c
	fmt.Println("✅ Contact ajouté avec succès.\n")
}

// listContacts affiche tous les contacts en utilisant la méthode Display().
func listContacts() {
	if len(contacts) == 0 {
		fmt.Println("Aucun contact enregistré.\n")
		return
	}

	fmt.Println("=== Liste des contacts ===")
	for _, c := range contacts {
		c.Display()
	}
	fmt.Println()
}

// deleteContact supprime un contact par son ID.
func deleteContact(reader *bufio.Reader) {
	fmt.Print("ID du contact à supprimer : ")
	idStr, _ := reader.ReadString('\n')
	idStr = strings.TrimSpace(idStr)
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("❌ ID invalide.")
		return
	}

	if _, ok := contacts[id]; !ok {
		fmt.Println("⚠️ Aucun contact avec cet ID.")
		return
	}

	delete(contacts, id)
	fmt.Println("✅ Contact supprimé.\n")
}

// updateContact récupère un *Contact et appelle sa méthode Update().
func updateContact(reader *bufio.Reader) {
	fmt.Print("ID du contact à modifier : ")
	idStr, _ := reader.ReadString('\n')
	idStr = strings.TrimSpace(idStr)
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("❌ ID invalide.")
		return
	}

	c, ok := contacts[id]
	if !ok {
		fmt.Println("⚠️ Aucun contact avec cet ID.")
		return
	}

	fmt.Printf("Nouveau nom (actuel: %s) : ", c.Name)
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	fmt.Printf("Nouvel email (actuel: %s) : ", c.Email)
	email, _ := reader.ReadString('\n')
	email = strings.TrimSpace(email)

	c.Update(name, email)
	fmt.Println("✅ Contact mis à jour.\n")
}


