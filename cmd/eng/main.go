package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const engineAddr = "http://127.0.0.1:8085"

func main() {
	// Arg yoksa REPL
	if len(os.Args) < 2 {
		repl()
		return
	}

	// Tek komut modu (opsiyonel)
	runCommand(os.Args[1], os.Args[2:])
}

func repl() {
	fmt.Println("eng interactive mode")
	fmt.Println("type 'help' for commands, 'exit' to quit")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("eng> ")

		// Ctrl+D (EOF)
		if !scanner.Scan() {
			fmt.Println()
			return
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		cmd := parts[0]
		args := []string{}
		if len(parts) > 1 {
			args = parts[1:]
		}

		if cmd == "exit" || cmd == "quit" {
			return
		}

		runCommand(cmd, args)
	}
}

func runCommand(cmd string, args []string) {
	switch cmd {
	case "help":
		printHelp()
	case "ping":
		ping()
	case "version":
		version()
	case "apps":
		listApps()
	case "apply":
		apply(args)
	default:
		fmt.Println("unknown command:", cmd)
	}
}

func printHelp() {
	fmt.Println("commands:")
	fmt.Println("  ping                 -> GET /health")
	fmt.Println("  version              -> GET /version")
	fmt.Println("  apps                 -> GET /apps")
	fmt.Println("  apply <app.json>     -> POST /apps/apply")
	fmt.Println("  help")
	fmt.Println("  exit")
}

func httpGet(path string) (int, []byte, error) {
	client := &http.Client{Timeout: 5 * time.Second}

	resp, err := client.Get(engineAddr + path)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, body, nil
}

func ping() {
	status, body, err := httpGet("/health")
	if err != nil {
		fmt.Println("engine not reachable:", err)
		return
	}
	fmt.Printf("status=%d body=%s", status, string(body))
}

func version() {
	status, body, err := httpGet("/version")
	if err != nil {
		fmt.Println("engine not reachable:", err)
		return
	}
	fmt.Printf("status=%d version=%s", status, string(body))
}

func listApps() {
	status, body, err := httpGet("/apps")
	if err != nil {
		fmt.Println("engine not reachable:", err)
		return
	}
	fmt.Printf("status=%d apps=%s\n", status, string(body))
}

func apply(args []string) {
	if len(args) < 1 {
		fmt.Println("usage: apply <app.json>")
		return
	}

	data, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Println("file error:", err)
		return
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(engineAddr+"/apps/apply", "application/json", bytes.NewBuffer(data))
	if err != nil {
		fmt.Println("engine not reachable:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("status=%d body=%s\n", resp.StatusCode, string(body))
}
