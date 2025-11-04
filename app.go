package main

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

//
// ====== CONTACT ======
//

type Contact struct {
	ID    int
	Name  string
	Email string
}

// Constructeur : crée un contact et vérifie les données
func NewContact(id int, name, email string) (*Contact, error) {
	if id <= 0 {
		return nil, fmt.Errorf("l'ID doit être positif")
	}
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("le nom est obligatoire")
	}
	if strings.TrimSpace(email) == "" || !strings.Contains(email, "@") {
		return nil, fmt.Errorf("email invalide")
	}
	return &Contact{ID: id, Name: name, Email: email}, nil
}

// Afficher un contact
func (c *Contact) Display() {
	fmt.Printf("ID: %d | Nom: %s | Email: %s\n", c.ID, c.Name, c.Email)
}

// Mettre à jour un contact
func (c *Contact) Update(newName, newEmail string) {
	if strings.TrimSpace(newName) != "" {
		c.Name = newName
	}
	if strings.TrimSpace(newEmail) != "" {
		c.Email = newEmail
	}
}

//
// ====== APP (menu + handlers) ======
//

type App struct {
	store  Storer
	reader *bufio.Reader
}

func NewApp(store Storer, reader *bufio.Reader) *App {
	return &App{
		store:  store,
		reader: reader,
	}
}

func (a *App) Run() {
	for {
		fmt.Println("=== Mini-CRM (v3) ===")
		fmt.Println("1) Ajouter un contact")
		fmt.Println("2) Lister les contacts")
		fmt.Println("3) Supprimer un contact")
		fmt.Println("4) Mettre à jour un contact")
		fmt.Println("5) Quitter")
		fmt.Print("Votre choix : ")

		choiceStr, _ := a.reader.ReadString('\n')
		choiceStr = strings.TrimSpace(choiceStr)

		switch choiceStr {
		case "1":
			a.handleAddContact()
		case "2":
			a.handleListContacts()
		case "3":
			a.handleDeleteContact()
		case "4":
			a.handleUpdateContact()
		case "5":
			fmt.Println("Au revoir 👋")
			return
		default:
			fmt.Println("Choix invalide, réessayez.\n")
		}
	}
}

// petite fonction utilitaire pour lire une ligne
func (a *App) readLine(prompt string) string {
	fmt.Print(prompt)
	line, _ := a.reader.ReadString('\n')
	return strings.TrimSpace(line)
}

func (a *App) handleAddContact() {
	idStr := a.readLine("ID : ")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("❌ ID invalide (doit être un nombre)")
		return
	}

	name := a.readLine("Nom : ")
	email := a.readLine("Email : ")

	c, err := NewContact(id, name, email)
	if err != nil {
		fmt.Println("❌ Erreur :", err)
		return
	}

	if err := a.store.Add(c); err != nil {
		fmt.Println("❌ Erreur :", err)
		return
	}

	fmt.Println("✅ Contact ajouté avec succès.\n")
}

func (a *App) handleListContacts() {
	contacts, err := a.store.GetAll()
	if err != nil {
		fmt.Println("❌ Erreur :", err)
		return
	}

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

func (a *App) handleDeleteContact() {
	idStr := a.readLine("ID du contact à supprimer : ")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("❌ ID invalide.")
		return
	}

	if err := a.store.Delete(id); err != nil {
		fmt.Println("❌ Erreur :", err)
		return
	}

	fmt.Println("✅ Contact supprimé.\n")
}

func (a *App) handleUpdateContact() {
	idStr := a.readLine("ID du contact à modifier : ")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("❌ ID invalide.")
		return
	}

	c, err := a.store.GetByID(id)
	if err != nil {
		fmt.Println("❌ Erreur :", err)
		return
	}

	name := a.readLine(fmt.Sprintf("Nouveau nom (actuel: %s) : ", c.Name))
	email := a.readLine(fmt.Sprintf("Nouvel email (actuel: %s) : ", c.Email))

	c.Update(name, email)
	fmt.Println("✅ Contact mis à jour.\n")
}
