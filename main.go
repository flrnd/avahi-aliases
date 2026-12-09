package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	if err := run(ctx); err != nil {
		stop()
		log.Fatal(err)
	}
}

func run(ctx context.Context) (err error) {
	aliases, err := loadAliases("aliases.conf")
	if err != nil {
		return err
	}

	client, err := NewAvahiClient()
	if err != nil {
		return err
	}

	defer func() {
		if closeErr := client.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close Avahi client: %w", closeErr))
		}
	}()

	log.Printf("Avahi hostname: %s", client.Hostname())

	if err := client.RegisterAliases(aliases); err != nil {
		return err
	}

	<-ctx.Done()

	log.Println("Shutting down Avahi aliases publisher")

	return nil
}
