package main

import (
	"fmt"
	"os"
	"time"

	"chatgpt-auto/internal/chatgpt"
)

const loginHelp = `chatgpt login - open ChatGPT in a visible Chrome and save the session

Usage:
  chatgpt login [flags]

Flags:
  --url URL            app URL (default https://chatgpt.com/)
  --profile DIR        Chrome profile directory (default data/chatgpt-profile)
  --chrome-path PATH   Chrome binary override
  --cdp-port N         force CDP port
  --login-timeout DUR  how long to wait for the composer (default 10m)
  --headless           use headless Chrome (not recommended for login)
  --verbose            progress on stderr
`

func cmdLogin(argv []string) error {
	a, err := parseArgs(argv,
		[]string{"url", "profile", "chrome-path", "cdp-port", "login-timeout"},
		[]string{"headless", "verbose", "help"})
	if err != nil {
		return chatgptError("usage", "%v", err)
	}
	if a.boolFlag("help", false) {
		fmt.Print(loginHelp)
		return nil
	}
	cfg := chatgpt.DefaultConfig()
	cfg.Headless = a.boolFlag("headless", false)
	cfg.Verbose = a.boolFlag("verbose", false)
	cfg.BaseURL = a.stringFlag("url", chatgpt.DefaultURL)
	cfg.Chrome.ProfileDir = a.stringFlag("profile", "data/chatgpt-profile")
	cfg.Chrome.ChromeBin = a.stringFlag("chrome-path", "")
	if cfg.Chrome.CDPPort, err = a.intFlag("cdp-port", 0); err != nil {
		return chatgptError("usage", "%v", err)
	}
	if cfg.LoginTimeout, err = a.durationFlag("login-timeout", cfg.LoginTimeout); err != nil {
		return chatgptError("usage", "%v", err)
	}
	if err := cfg.Validate(); err != nil {
		return chatgptError("usage", "%v", err)
	}
	if !cfg.Headless {
		if st := cfg.Chrome.ReadState(); st != nil && st.Headless && cfg.Chrome.CdpAliveOn(st.Port, 500*time.Millisecond) {
			fmt.Fprintln(os.Stderr, "[chatgpt] restarting headless Chrome in headed mode")
			if _, _, _, err := cfg.Chrome.Stop(); err != nil {
				return chatgptError("browser", "%v", err)
			}
		}
	}
	fmt.Fprintf(os.Stderr, "[chatgpt] opening chatgpt.com; log in in the Chrome window (timeout %s)\n", cfg.LoginTimeout)
	session, err := chatgpt.Attach(cfg)
	if err != nil {
		return err
	}
	state, err := session.Page.Info()
	if err == nil && (state == nil || state.URL == "about:blank") {
		if err := session.Page.Navigate(cfg.BaseURL); err != nil {
			return chatgptError("browser", "navigate: %v", err)
		}
	}
	deadline := time.Now().Add(cfg.LoginTimeout)
	last := ""
	for {
		st, err := session.State()
		if err != nil {
			return chatgptError("browser", "read login state: %v", err)
		}
		if st.State == "ready" {
			fmt.Fprintf(os.Stderr, "[chatgpt] logged in; profile saved at %s\n", cfg.Chrome.ProfileDir)
			return nil
		}
		if st.State != last && cfg.Verbose {
			fmt.Fprintf(os.Stderr, "[chatgpt] state=%s reason=%s\n", st.State, st.Reason)
		}
		last = st.State
		if time.Now().After(deadline) {
			session.Debug("login-timeout")
			return chatgptError("timeout", "login was not completed within %s", cfg.LoginTimeout)
		}
		time.Sleep(cfg.Poll)
	}
}
