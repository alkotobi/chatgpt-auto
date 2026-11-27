package chatgpt

import "encoding/json"

type Selectors struct {
	Input     []string
	Send      []string
	Stop      []string
	Assistant []string
	User      []string
	Image     []string
	Model     []string
}

func DefaultSelectors() Selectors {
	return Selectors{
		Input: []string{
			"#prompt-textarea",
			"[data-chatgpt-composer] [contenteditable='true']",
			"[data-composer-input] [contenteditable='true']",
			"textarea[data-id='root']",
			"div[contenteditable='true'][data-placeholder]",
			"[contenteditable='true'][role='textbox']",
			"[contenteditable='true']",
			"textarea",
		},
		Send: []string{
			"[data-testid='send-button']",
			"button[aria-label='Send prompt']",
			"button[aria-label*='Send']",
			"[data-chatgpt-composer] button[type='submit']",
			"button[type='submit']",
		},
		Stop: []string{
			"[data-testid='stop-button']",
			"[data-chatgpt-composer] button[aria-label='Stop']",
			"button[aria-label*='Stop generating']",
			"button[aria-label*='Stop']",
			"[data-testid='stop-generating-button']",
		},
		Assistant: []string{
			"[data-response-body]",
			"[data-virtualized-turn] [data-response-body]",
			"[data-message-author-role='assistant']",
			"[data-dil-response]",
			".agent-turn .markdown",
			".markdown",
		},
		User: []string{
			"[data-conversation-role='user']",
			"[data-user-message-bubble]",
			"[data-message-author-role='user']",
			"[data-virtualized-turn] [data-conversation-role='user']",
		},
		Image: []string{
			"[data-response-body] img[src]",
			"[data-testid='generated-image-preview'] img",
			"[data-web-image-tile] img",
			"img[src]",
			"[data-testid^='image'] img",
			"picture img",
		},
		Model: []string{
			"[data-composer-model-picker]",
			"[data-composer-trailing-picker]",
			"[data-testid='model-selector']",
			"button[aria-label*='model']",
			"button[data-testid*='model']",
		},
	}
}

func (s *Selectors) Override(name, value string) bool {
	parts := splitList(value)
	if len(parts) == 0 {
		return false
	}
	switch name {
	case "input":
		s.Input = parts
	case "send":
		s.Send = parts
	case "stop":
		s.Stop = parts
	case "assistant":
		s.Assistant = parts
	case "user":
		s.User = parts
	case "image":
		s.Image = parts
	case "model":
		s.Model = parts
	default:
		return false
	}
	return true
}

func splitList(value string) []string {
	var out []string
	for _, part := range splitComma(value) {
		if p := trimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func jsArray(items []string) string {
	raw, _ := json.Marshal(items)
	return string(raw)
}

func trimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && isSpace(s[start]) {
		start++
	}
	for end > start && isSpace(s[end-1]) {
		end--
	}
	return s[start:end]
}

func splitComma(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == ',' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}

func isSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}
