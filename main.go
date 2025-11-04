package main

import (
	"bufio"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	// stockage en mémoire qui respecte l'interface Storer
	store := NewMemoryStore()

	// Application
	app := NewApp(store, reader)
	app.Run()
}



