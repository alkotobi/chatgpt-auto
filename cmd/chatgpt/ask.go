package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"chatgpt-auto/internal/chatgpt"
)

const askHelp = `chatgpt ask - send a prompt to chatgpt.com and wait for the answer

Usage:
  chatgpt ask "prompt" [flags]

Session/browser flags:
  --url URL              app URL (default https://chatgpt.com/; useful for mocks)
  --profile DIR          Chrome profile directory (default data/chatgpt-profile)
  --chrome-path PATH     Chrome binary override
  --cdp-port N           force CDP port (default: reuse state or first free in 9322-9372)
  --headed               show the Chrome window (default: headless)
  --headless             force headless Chrome

Prompt/answer flags:
  --prompt TEXT          prompt instead of a positional argument
  --attach PATH          file to upload before sending (repeatable / comma-separated)
  --new-chat             force a fresh chat even when --conversation is set
  --conversation ID|URL  continue a chat by /c/<id> or full chatgpt.com URL
  --model NAME           select a model from the UI dropdown (best effort)
  --timeout DURATION     overall wait per attempt (default 3m)
  --poll DURATION        polling interval (default 500ms)
  --stable DURATION      answer must stay unchanged this long (default 1500ms)
  --image-wait DURATION  max wait for images to finish loading (default 20s)
  --retry N              retries on timeout (default 1)
  --retry-delay DURATION delay between retries (default 2s)

Image flags:
  --images MODE          save|base64|both|none (default save)
  --image-dir DIR        output directory (default data/out)
  --min-image-size WxH   skip images smaller than this (default 64x64; 0 disables)
  --max-images N         max images per answer (default 20; 0 = unlimited)

Output/debug flags:
  --format text|json     stdout format (default json)
  --out FILE             write result to file instead of stdout
  --verbose              progress on stderr
  --debug                dump HTML + screenshot to data/debug on failure
  --selector-input CSS       comma-separated composer selectors
  --selector-send CSS        comma-separated send button selectors
  --selector-stop CSS        comma-separated stop button selectors
  --selector-assistant CSS   comma-separated assistant turn selectors
  --selector-user CSS        comma-separated user turn selectors
  --selector-image CSS       comma-separated image selectors
  --selector-model CSS       comma-separated model selector triggers
`

var askValueFlags = []string{
	"url", "profile", "chrome-path", "cdp-port", "prompt", "conversation", "model",
	"timeout", "poll", "stable", "image-wait", "retry", "retry-delay",
	"images", "image-dir", "min-image-size", "max-images",
	"format", "out", "attach",
	"selector-input", "selector-send", "selector-stop", "selector-assistant",
	"selector-user", "selector-image", "selector-model",
}

var askBoolFlags = []string{"headed", "headless", "new-chat", "verbose", "debug", "help"}

func cmdAsk(argv []string) error {
	a, err := parseArgs(argv, askValueFlags, askBoolFlags)
	if err != nil {
		return chatgptError("usage", "%v", err)
	}
	if a.boolFlag("help", false) {
		fmt.Print(askHelp)
		return nil
	}
	prompt := strings.TrimSpace(a.stringFlag("prompt", strings.Join(a.positional, " ")))
	if prompt == "" {
		return chatgptError("usage", "a prompt is required (positional or --prompt)")
	}
	format := a.stringFlag("format", "json")
	if format != "json" && format != "text" {
		return chatgptError("usage", "--format must be json or text")
	}
	imageMode := a.stringFlag("images", "save")
	switch imageMode {
	case "save", "base64", "both", "none":
	default:
		return chatgptError("usage", "--images must be save, base64, both, or none")
	}
	cfg := chatgpt.DefaultConfig()
	cfg.Headless = !a.boolFlag("headed", false)
	if a.boolFlag("headless", false) {
		cfg.Headless = true
	}
	cfg.Debug = a.boolFlag("debug", false)
	cfg.Verbose = a.boolFlag("verbose", false)
	cfg.BaseURL = a.stringFlag("url", chatgpt.DefaultURL)
	cfg.Selectors = chatgpt.DefaultSelectors()
	overrides := map[string]string{
		"input": a.stringFlag("selector-input", ""), "send": a.stringFlag("selector-send", ""),
		"stop": a.stringFlag("selector-stop", ""), "assistant": a.stringFlag("selector-assistant", ""),
		"user": a.stringFlag("selector-user", ""), "image": a.stringFlag("selector-image", ""),
		"model": a.stringFlag("selector-model", ""),
	}
	for name, value := range overrides {
		if value != "" {
			_ = cfg.Selectors.Override(name, value)
		}
	}
	if cfg.Chrome.CDPPort, err = a.intFlag("cdp-port", 0); err != nil {
		return chatgptError("usage", "%v", err)
	}
	cfg.Chrome.ProfileDir = a.stringFlag("profile", "data/chatgpt-profile")
	cfg.Chrome.ChromeBin = a.stringFlag("chrome-path", "")
	if cfg.Timeout, err = a.durationFlag("timeout", cfg.Timeout); err != nil {
		return chatgptError("usage", "%v", err)
	}
	if cfg.Poll, err = a.durationFlag("poll", cfg.Poll); err != nil {
		return chatgptError("usage", "%v", err)
	}
	if cfg.Stable, err = a.durationFlag("stable", cfg.Stable); err != nil {
		return chatgptError("usage", "%v", err)
	}
	if cfg.ImageWait, err = a.durationFlag("image-wait", cfg.ImageWait); err != nil {
		return chatgptError("usage", "%v", err)
	}
	if cfg.Retry, err = a.intFlag("retry", cfg.Retry); err != nil {
		return chatgptError("usage", "%v", err)
	}
	if cfg.RetryDelay, err = a.durationFlag("retry-delay", cfg.RetryDelay); err != nil {
		return chatgptError("usage", "%v", err)
	}
	if cfg.MinImageW, cfg.MinImageH, err = a.sizeFlag("min-image-size", cfg.MinImageW, cfg.MinImageH); err != nil {
		return chatgptError("usage", "%v", err)
	}
	if cfg.MaxImages, err = a.intFlag("max-images", cfg.MaxImages); err != nil {
		return chatgptError("usage", "%v", err)
	}
	if err := cfg.Validate(); err != nil {
		return chatgptError("usage", "%v", err)
	}
	target := cfg.BaseURL
	if !a.boolFlag("new-chat", false) {
		if raw := strings.TrimSpace(a.stringFlag("conversation", "")); raw != "" {
			target = chatgpt.ConversationURL(raw)
			if target == "" {
				return chatgptError("usage", "--conversation must be a /c/<id> or chatgpt.com URL")
			}
		}
	}
	started := time.Now()
	var lastErr error
	for attempt := 0; attempt <= cfg.Retry; attempt++ {
		if attempt > 0 {
			fmt.Fprintf(os.Stderr, "[chatgpt] retry %d/%d after %s\n", attempt, cfg.Retry, cfg.RetryDelay)
			time.Sleep(cfg.RetryDelay)
		}
		attach := a.stringSliceFlag("attach")
		answer, err := runAsk(cfg, target, prompt, a.stringFlag("model", ""), imageMode, a.stringFlag("image-dir", ""), attach)
		if err == nil {
			answer.DurationMS = time.Since(started).Milliseconds()
			return writeAnswer(answer, format, a.stringFlag("out", ""), imageMode)
		}
		lastErr = err
		var ce *chatgpt.Error
		if !asError(err, &ce) || ce.Kind != "timeout" {
			break
		}
	}
	return lastErr
}

func runAsk(cfg chatgpt.Config, target, prompt, model, imageMode, imageDir string, attach []string) (*chatgpt.Answer, error) {
	session, err := chatgpt.Open(cfg, target)
	if err != nil {
		return nil, err
	}
	if cfg.Verbose {
		fmt.Fprintf(os.Stderr, "[chatgpt] sending prompt (%d chars)\n", len(prompt))
	}
	if err := session.SelectModel(model); err != nil {
		return nil, err
	}
	if len(attach) > 0 {
		if err := session.AttachFiles(attach); err != nil {
			return nil, err
		}
	}
	if err := session.Send(prompt); err != nil {
		return nil, err
	}
	text, err := session.WaitAnswer()
	if err != nil {
		return nil, err
	}
	images, err := session.ExtractImages(imageMode, imageDir)
	if err != nil {
		return nil, err
	}
	conversationID := ""
	if info, err := session.Page.Info(); err == nil && info != nil {
		conversationID = chatgpt.ConversationIDFromURL(info.URL)
	}
	return &chatgpt.Answer{
		Text:           chatgpt.CleanText(text),
		Images:         images,
		ConversationID: conversationID,
		Model:          model,
	}, nil
}

func writeAnswer(answer *chatgpt.Answer, format, out, imageMode string) error {
	var writer *os.File = os.Stdout
	if out != "" {
		file, err := os.Create(out)
		if err != nil {
			return chatgptError("io", "create --out file: %v", err)
		}
		defer file.Close()
		writer = file
	}
	if format == "json" {
		encoder := json.NewEncoder(writer)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(answer); err != nil {
			return chatgptError("io", "write JSON: %v", err)
		}
		return nil
	}
	if _, err := fmt.Fprintln(writer, answer.Text); err != nil {
		return chatgptError("io", "write text: %v", err)
	}
	for _, image := range answer.Images {
		if image.Path != "" {
			fmt.Fprintf(os.Stderr, "image: %s\n", image.Path)
		} else if imageMode == "base64" && image.DataURL != "" {
			fmt.Fprintf(os.Stderr, "image: base64 (%d bytes)\n", image.Bytes)
		}
	}
	return nil
}

func chatgptError(kind, format string, args ...any) error {
	return &chatgpt.Error{Kind: kind, Message: fmt.Sprintf(format, args...)}
}

func asError(err error, target **chatgpt.Error) bool {
	for err != nil {
		if ce, ok := err.(*chatgpt.Error); ok {
			*target = ce
			return true
		}
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}
