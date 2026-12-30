package main

// Nur zum Testen des controller-Pakets.
//
//	go run .                          nur Setup prüfen, ändert nichts
//	go run . service players          mehrere Befehle nacheinander
//	go run . -src /tmp/leer players   anderer Ordner, z.B. für Fehlerfälle

import (
	"flag"
	"fmt"
	"mchicken_agent/internal/controller"
	"os"
	"strings"
	"time"
)

const defaultSrc = "/mnt/serverData/mcDomiCreate/"

func main() {
	src := flag.String("src", defaultSrc, "Ordner mit der Compose-Datei")
	flag.Parse()
	fmt.Println("src:", *src)

	// Setup läuft immer, damit man beide Fehlermeldungen vergleichen kann.
	ok := report("CheckIfComposeExists", func() (string, error) {
		return "", controller.CheckIfComposeExists(*src)
	})

	var server controller.Server
	created := report("NewServer", func() (string, error) {
		var err error
		server, err = controller.NewServer(*src)
		return "", err
	})
	if !created {
		os.Exit(1)
	}

	for _, name := range flag.Args() {
		passed := report(name, func() (string, error) {
			return runCmd(name, server)
		})
		ok = ok && passed
	}

	if !ok {
		os.Exit(1)
	}
}

func runCmd(name string, server controller.Server) (string, error) {
	switch name {
	case "start":
		return server.Start()
	case "stop":
		return server.Stop()
	case "restart":
		return server.Restart()
	case "service":
		// %q macht auch leere Namen und Zeilenumbrüche sichtbar
		return fmt.Sprintf("%q", server.GetServiceName()), nil
	case "players":
		online, maxPlayers, err := server.GetPlayerCount()
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("online: %d, max: %d", online, maxPlayers), nil
	default:
		return "", fmt.Errorf("unknown command %q (start, stop, restart, service, players)", name)
	}
}

// report führt run aus und gibt Ergebnis, Dauer und Fehler aus.
func report(name string, run func() (string, error)) bool {
	start := time.Now()
	out, err := run()
	duration := time.Since(start).Round(time.Millisecond)

	if err != nil {
		fmt.Printf("\n[FEHLER] %s (%s)\n%v\n", name, duration, err)
		return false
	}

	fmt.Printf("\n[OK] %s (%s)\n", name, duration)
	if out = strings.TrimSpace(out); out != "" {
		fmt.Println(out)
	}
	return true
}
