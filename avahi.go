package main

import (
	"errors"
	"fmt"
	"log"

	"github.com/godbus/dbus/v5"
)

const (
	avahiBus    = "org.freedesktop.Avahi"
	avahiServer = avahiBus + ".Server"
	avahiGroup  = avahiBus + ".EntryGroup"
)

// AvahiClient manages DNS record publication through Avahi's D-Bus API.
type AvahiClient struct {
	conn     *dbus.Conn
	server   dbus.BusObject
	group    dbus.BusObject
	hostname string
}

// NewAvahiClient connects to Avahi and initializes an entry group.
func NewAvahiClient() (*AvahiClient, error) {
	conn, err := dbus.ConnectSystemBus()
	if err != nil {
		return nil, fmt.Errorf("connect to system bus: %w", err)
	}

	client := &AvahiClient{
		conn:   conn,
		server: conn.Object(avahiBus, "/"),
	}

	if err := client.initialize(); err != nil {
		return nil, errors.Join(err, conn.Close())
	}
	return client, nil
}

// initialize retrieves the canonical hostname and creates an entry group.
func (c *AvahiClient) initialize() error {
	err := c.server.Call(
		avahiServer+".GetHostNameFqdn", 0,
	).Store(&c.hostname)
	if err != nil {
		return fmt.Errorf("get hostname: %w", err)
	}

	var path dbus.ObjectPath

	err = c.server.Call(
		avahiServer+".EntryGroupNew", 0,
	).Store(&path)
	if err != nil {
		return fmt.Errorf("create entry group: %w", err)
	}

	c.group = c.conn.Object(avahiBus, path)

	return nil
}

// Hostname returns the canonical fully qualified hostname advertised by Avahi.
func (c *AvahiClient) Hostname() string {
	return c.hostname
}

// Close closes the D-Bus connection and releases the associated entry group.
func (c *AvahiClient) Close() error {
	return c.conn.Close()
}

// AddAlias adds a CNAME record pointing to the canonical hostname.
// The record is not published until Commit is called.
func (c *AvahiClient) AddAlias(alias string) error {
	hostname := alias + "." + c.hostname
	rdata := encodeDNSName(c.hostname)

	return c.group.Call(
		avahiGroup+".AddRecord",
		0,
		int32(-1),
		int32(-1),
		uint32(0),
		hostname,
		uint16(1),
		uint16(5),
		uint32(120),
		rdata,
	).Err
}

// Commit submits the entry group's records for publication.
// Successful submission does not guarantee that registration has completed.
func (c *AvahiClient) Commit() error {
	return c.group.Call(avahiGroup+".Commit", 0).Err
}

// State returns the current registration state of the entry group.
func (c *AvahiClient) State() (int32, error) {
	var state int32

	err := c.group.Call(
		avahiGroup+".GetState", 0,
	).Store(&state)

	return state, err
}

// RegisterAliases adds the provided aliases to the Avahi entry group
// and commits the group for publication.
func (c *AvahiClient) RegisterAliases(aliases []string) error {
	for _, alias := range aliases {
		if err := c.AddAlias(alias); err != nil {
			return fmt.Errorf("add alias %q: %w", alias, err)
		}

		log.Printf("Registering %s.%s", alias, c.Hostname())
	}

	if err := c.Commit(); err != nil {
		return fmt.Errorf("commit entry group: %w", err)
	}

	return nil
}
