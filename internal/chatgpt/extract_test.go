package chatgpt

import (
	"os"
	"strings"
	"testing"
)

func TestNormalizeText(t *testing.T) {
	got := NormalizeText("  hello\n\tworld   again ")
	want := "hello world again"
	if got != want {
		t.Fatalf("NormalizeText = %q, want %q", got, want)
	}
}

func TestCleanTextFixture(t *testing.T) {
	raw, err := os.ReadFile("testdata/answer.txt")
	if err != nil {
		t.Fatal(err)
	}
	text := CleanText(string(raw))
	for _, want := range []string{"Here are three options:", "1. Alpha", "2. Beta", "3. Gamma"} {
		if !strings.Contains(text, want) {
			t.Fatalf("CleanText lost %q:\n%s", want, text)
		}
	}
	for _, dropped := range []string{"Copy", "Regenerate", "Read aloud"} {
		if strings.Contains(text, dropped) {
			t.Fatalf("CleanText kept UI label %q:\n%s", dropped, text)
		}
	}
	if strings.Contains(text, "\n\n\n") {
		t.Fatalf("CleanText left blank runs:\n%s", text)
	}
}

func TestConversationID(t *testing.T) {
	cases := map[string]string{
		"https://chatgpt.com/c/1234abcd-56ef-7890-abcd-1234567890ab": "1234abcd-56ef-7890-abcd-1234567890ab",
		"1234abcd-56ef-7890-abcd-1234567890ab":                       "1234abcd-56ef-7890-abcd-1234567890ab",
		"https://chatgpt.com/":                                       "",
		"":                                                           "",
	}
	for input, want := range cases {
		if got := ConversationIDFromURL(input); got != want {
			t.Errorf("ConversationIDFromURL(%q) = %q, want %q", input, got, want)
		}
	}
	if got := ConversationURL("1234abcd-56ef-7890-abcd"); got != "https://chatgpt.com/c/1234abcd-56ef-7890-abcd" {
		t.Errorf("ConversationURL = %q", got)
	}
	if got := ConversationURL("https://example.com/c/1234abcd"); got != "" {
		t.Errorf("ConversationURL accepted foreign host: %q", got)
	}
}

func TestClassifyPage(t *testing.T) {
	cases := map[string]string{
		"Welcome backLog in":               "login",
		"Verify you are human":             "blocked",
		"You've reached the message limit": "limit",
		"Something went wrong":             "error",
		"ChatGPT 5\nAsk anything":          "ready",
	}
	for body, want := range cases {
		if got := ClassifyPage(body); got != want {
			t.Errorf("ClassifyPage(%q) = %q, want %q", body, got, want)
		}
	}
}

func TestSourceKindAndDataURL(t *testing.T) {
	if got := SourceKind("data:image/png;base64,AAA"); got != "data" {
		t.Errorf("SourceKind(data) = %q", got)
	}
	if got := SourceKind("blob:https://chatgpt.com/abc"); got != "blob" {
		t.Errorf("SourceKind(blob) = %q", got)
	}
	if got := SourceKind("https://chatgpt.com/x.png"); got != "http" {
		t.Errorf("SourceKind(http) = %q", got)
	}
	data, mimeType, err := decodeDataURL("data:image/png;base64,aGVsbG8=")
	if err != nil || string(data) != "hello" || mimeType != "image/png" {
		t.Fatalf("decodeDataURL = %q %q %v", data, mimeType, err)
	}
	if ext := ExtensionForMIME("image/jpeg"); ext != ".jpg" {
		t.Errorf("ExtensionForMIME(jpeg) = %q", ext)
	}
}
