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

// contacts stocke les contacts en mémoire (clé = ID)
var contacts = make(map[int]Contact)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("=== Mini-CRM ===")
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

// addContact ajoute un contact en demandant les informations à l'utilisateur.
func addContact(reader *bufio.Reader) {
	fmt.Print("ID : ")
	idStr, _ := reader.ReadString('\n')
	idStr = strings.TrimSpace(idStr)
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("❌ ID invalide (doit être un nombre)")
		return
	}

	fmt.Print("Nom : ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	fmt.Print("Email : ")
	email, _ := reader.ReadString('\n')
	email = strings.TrimSpace(email)

	// comma ok idiom : vérifier si l'ID existe déjà
	if _, ok := contacts[id]; ok {
		fmt.Println("⚠️ Un contact avec cet ID existe déjà.")
		return
	}

	c := Contact{ID: id, Name: name, Email: email}
	contacts[id] = c
	fmt.Println("✅ Contact ajouté avec succès.\n")
}

// listContacts affiche tous les contacts.
func listContacts() {
	if len(contacts) == 0 {
		fmt.Println("Aucun contact enregistré.\n")
		return
	}

	fmt.Println("=== Liste des contacts ===")
	for _, c := range contacts {
		fmt.Printf("ID: %d | Nom: %s | Email: %s\n", c.ID, c.Name, c.Email)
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

	// comma ok idiom : vérifier si l'ID existe
	if _, ok := contacts[id]; !ok {
		fmt.Println("⚠️ Aucun contact avec cet ID.")
		return
	}

	delete(contacts, id)
	fmt.Println("✅ Contact supprimé.\n")
}

// updateContact met à jour un contact existant.
func updateContact(reader *bufio.Reader) {
	fmt.Print("ID du contact à modifier : ")
	idStr, _ := reader.ReadString('\n')
	idStr = strings.TrimSpace(idStr)
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("❌ ID invalide.")
		return
	}

	c, ok := contacts[id] // comma ok idiom
	if !ok {
		fmt.Println("⚠️ Aucun contact avec cet ID.")
		return
	}

	fmt.Printf("Nouveau nom (actuel: %s) : ", c.Name)
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)
	if name == "" {
		name = c.Name
	}

	fmt.Printf("Nouvel email (actuel: %s) : ", c.Email)
	email, _ := reader.ReadString('\n')
	email = strings.TrimSpace(email)
	if email == "" {
		email = c.Email
	}

	c.Name = name
	c.Email = email
	contacts[id] = c
	fmt.Println("✅ Contact mis à jour.\n")
}

