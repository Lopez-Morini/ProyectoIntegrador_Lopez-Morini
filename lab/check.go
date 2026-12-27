// Prueba de laboratorio. No forma parte del backend.
package main

import (
	"context"
	_ "embed"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
)

//go:embed relay.py
var relay string

func expose(ctx context.Context, service string) string {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	go func() {
		defer listener.Close()
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}
		defer conn.Close()
		cmd := exec.CommandContext(ctx, "docker", "compose", "-f", "compose.yaml", "exec", "-T", service, "python3", "-c", relay)
		// Pasar el descriptor evita que una copia de stdin bloquee el cierre del WS.
		socket, err := conn.(*net.TCPConn).File()
		if err != nil {
			log.Fatal(err)
		}
		defer socket.Close()
		cmd.Stdin, cmd.Stdout, cmd.Stderr = socket, socket, os.Stderr
		if err := cmd.Run(); err != nil && ctx.Err() == nil {
			log.Print(service, err)
		}
	}()
	return "ws://" + listener.Addr().String()
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// Los únicos destinos permitidos son los dos servicios del laboratorio.
	a, b := expose(ctx, "a"), expose(ctx, "b")
	fmt.Println("A", a, "B", b)
	script := "check.mjs"
	if len(os.Args) == 2 && os.Args[1] == "frontend" {
		script = "frontend.mjs"
	}
	cmd := exec.Command("node", script, a, b)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		cancel()
		log.Fatal(err)
	}
}
