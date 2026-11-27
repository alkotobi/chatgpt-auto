# chatgpt

CLI automation for the free ChatGPT web account at https://chatgpt.com/ (no API key).
Go 1.27.2 + go-rod, driving a persistent Google Chrome profile over CDP.

## Build

```bash
cd /Users/merhab/dev/ai_tools/chatGpt_auto
make build          # bin/chatgpt
make check          # gofmt + vet + tests + build
```

## First-time login

```bash
./bin/chatgpt login                    # visible Chrome; log in manually, then wait for "logged in"
./bin/chatgpt browser status           # profile path, pid, CDP port, lock state
```

The session lives in `data/chatgpt-profile`; Chrome stays running between calls.
Never delete that directory unless you intend to log out. Use `browser kill` to stop Chrome.

## Ask

```bash
./bin/chatgpt ask "Explain TCP in 3 bullets"

./bin/chatgpt ask "Draw a red bicycle" --images save --image-dir data/out

./bin/chatgpt ask "continue" --conversation 1234abcd-56ef-7890-abcd-1234567890ab

./bin/chatgpt ask "Summarize this" --model 5 --format text --headed

./bin/chatgpt ask "hi" --images both --format json --out answer.json
```

Default output is JSON:

```json
{
  "text": "...",
  "images": [{"path": "/.../data/out/20260101-120000-01.png", "mime_type": "image/png", "width": 1024, "height": 1024, "bytes": 12345}],
  "conversation_id": "1234abcd-...",
  "duration_ms": 8150
}
```

`--format text` prints only the reply text; image paths go to stderr.

## Flags

Run `./bin/chatgpt ask --help`, `./bin/chatgpt login --help`, or `./bin/chatgpt browser --help`.
Everything is flag-driven: app URL (`--url`, useful for local mocks), profile, Chrome binary, CDP port, headed/headless, prompt,
conversation id, model, timeout/poll/stable/image-wait timing, retries, image mode/dir/size/count,
output format/file, verbosity/debug, and every DOM selector used to find composer,
send/stop buttons, assistant turns, images, and the model menu.

Useful overrides if ChatGPT changes its markup:

```bash
./bin/chatgpt ask "hi" \
  --selector-input '#prompt-textarea' \
  --selector-assistant "[data-message-author-role='assistant']" \
  --selector-stop "[data-testid='stop-button']" \
  --selector-image 'img[src]'
```

## Exit codes

`0` success, `1` other error, `2` usage, `3` login required, `4` blocked/rate-limited, `5` timeout.

## Notes

- Free-account limits and verification screens cannot be bypassed; run `login --headed` or `ask --headed` when ChatGPT asks for verification.
- Generated images are downloaded from `data:` / `blob:` / `https:` sources to `--image-dir`; `--images base64` embeds them in JSON instead.
- Each prompt starts a fresh chat unless `--conversation` is given (pass `--new-chat` to force a fresh chat).
- `--debug` writes HTML + screenshot to `data/debug/` on failure. Logs go to stderr only.
