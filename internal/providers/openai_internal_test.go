package providers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	openai "github.com/sashabaranov/go-openai"
)

func TestBuildOpenAIChatMessagesWithImage(t *testing.T) {
	msgs := buildOpenAIChatMessages([]Message{
		{
			Role:    "user",
			Content: "What is in this image?",
			Images: []ImageAttachment{{
				MIMEType: "image/png",
				Data:     []byte{0x89, 0x50, 0x4e, 0x47},
			}},
		},
	})

	if len(msgs) != 1 {
		t.Fatalf("message count = %d, want 1", len(msgs))
	}
	if msgs[0].Content != "" {
		t.Fatalf("expected empty string content when MultiContent is used, got %q", msgs[0].Content)
	}
	if len(msgs[0].MultiContent) != 2 {
		t.Fatalf("part count = %d, want 2", len(msgs[0].MultiContent))
	}
	if msgs[0].MultiContent[0].Type != openai.ChatMessagePartTypeText {
		t.Fatalf("expected first part text, got %#v", msgs[0].MultiContent[0])
	}
	if msgs[0].MultiContent[1].Type != openai.ChatMessagePartTypeImageURL {
		t.Fatalf("expected second part image_url, got %#v", msgs[0].MultiContent[1])
	}
	if msgs[0].MultiContent[1].ImageURL == nil {
		t.Fatal("expected image_url payload")
	}
	if !strings.HasPrefix(msgs[0].MultiContent[1].ImageURL.URL, "data:image/png;base64,") {
		t.Fatalf("unexpected image data URL: %q", msgs[0].MultiContent[1].ImageURL.URL)
	}
}

func TestOpenAIStreamMatchesToolArgumentsByIndex(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		chunks := []string{
			`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"first","function":{"name":"lookup"}},{"index":1,"id":"second","function":{"name":"lookup"}}]}}]}`,
			`{"choices":[{"delta":{"tool_calls":[{"index":1,"function":{"arguments":"{\"query\":"}},{"index":0,"function":{"arguments":"{\"query\":"}}]}}]}`,
			`{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"a\"}"}},{"index":1,"function":{"arguments":"\"b\"}"}}]}}]}`,
			"[DONE]",
		}
		for _, chunk := range chunks {
			_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
		}
	}))
	defer server.Close()

	provider := &OpenAIProvider{client: newOpenAIClient("test-key", server.URL)}
	events, err := provider.StreamComplete(t.Context(), CompleteRequest{Model: "test"})
	if err != nil {
		t.Fatal(err)
	}
	names := make(map[string]string)
	args := make(map[string]string)
	for event := range events {
		switch event.Type {
		case StreamToolCallStart:
			names[event.ToolCallID] = event.ToolCallName
		case StreamToolCallDelta:
			args[event.ToolCallID] += event.ToolCallArgs
		case StreamError:
			t.Fatal(event.Err)
		}
	}
	if names["first"] != "lookup" || names["second"] != "lookup" || len(args) != 2 ||
		args["first"] != `{"query":"a"}` || args["second"] != `{"query":"b"}` {
		t.Fatalf("unexpected streamed calls: names = %v, args = %v", names, args)
	}
}
