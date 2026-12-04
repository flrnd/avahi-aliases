package main

import (
	"log"
	"time"
)

func main() {
	client, err := NewAvahiClient()
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := client.Close(); err != nil {
			log.Printf("Failed to close Avahi client: %v", err)
		}
	}()

	log.Printf("Avahi hostname: %s", client.Hostname())

	aliases, err := loadAliases("aliases.conf")
	if err != nil {
		log.Fatal(err)
	}

	for _, alias := range aliases {
		if err := client.AddAlias(alias); err != nil {
			log.Fatalf("Add alias %q: %v", alias, err)
		}

		log.Printf("Registering %s.%s", alias, client.Hostname())
	}

	if err := client.Commit(); err != nil {
		log.Fatal(err)
	}

	time.Sleep(3 * time.Second)

	state, err := client.State()
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Entry group state: %d", state)

	select {}
}
