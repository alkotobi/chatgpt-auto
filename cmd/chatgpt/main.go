package main

import (
	"errors"
	"fmt"
	"os"

	"chatgpt-auto/internal/chatgpt"
)

const version = "0.1.0"

const usage = `chatgpt - drive the free ChatGPT web UI with a persistent Chrome profile

Usage:
  chatgpt login [flags]              one-time headed login; session lives in data/chatgpt-profile
  chatgpt ask "prompt" [flags]       send a prompt, wait, print text + images
  chatgpt browser status|kill|restart|reset [flags]
  chatgpt help
  chatgpt version

Run "chatgpt <command> --help" for all flags.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "ask":
		fail(cmdAsk(os.Args[2:]))
	case "login":
		fail(cmdLogin(os.Args[2:]))
	case "browser":
		fail(cmdBrowser(os.Args[2:]))
	case "help", "-h", "--help":
		fmt.Print(usage)
	case "version", "-v", "--version":
		fmt.Println(version)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
}

func fail(err error) {
	if err == nil {
		return
	}
	code := 1
	var ce *chatgpt.Error
	if errors.As(err, &ce) {
		switch ce.Kind {
		case "usage":
			code = 2
		case "login":
			code = 3
		case "blocked", "limit":
			code = 4
		case "timeout":
			code = 5
		}
	}
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
	os.Exit(code)
}
