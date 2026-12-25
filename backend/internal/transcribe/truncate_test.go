package transcribe

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestErrorMessagesKeepUTF8AtCut(t *testing.T) {
	body := []byte(strings.Repeat("a", 299) + "é" + strings.Repeat("b", 50))
	for name, got := range map[string]string{
		"elevenlabs": responseMessage(body),
		"openai":     openAIErrorMessage(body),
	} {
		if !utf8.ValidString(got) {
			t.Errorf("%s: message is not valid UTF-8: %q", name, got)
		}
		if len(got) > 300 {
			t.Errorf("%s: message is %d bytes, want at most 300", name, len(got))
		}
	}
}
