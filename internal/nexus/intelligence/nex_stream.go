package intelligence

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
)

type NexStreamingProvider interface {
	StreamNexReply(ctx context.Context, system, user string, emit func(string) error) (string, error)
}

var errIncompleteNexReply = errors.New("incomplete Nex answer")

// StreamNexReply accepts a regular response from servers that ignore stream.
// A failed stream must never trigger a second, potentially billable request.
func (p *OpenAIIntelligenceProvider) StreamNexReply(ctx context.Context, system, user string, emit func(string) error) (string, error) {
	if !p.Available(ctx) {
		return "", ErrIntelligenceUnavailable
	}
	resp, err := p.requestNexChat(ctx, system, user, true)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if !strings.HasPrefix(strings.ToLower(resp.Header.Get("Content-Type")), "text/event-stream") {
		return readNexJSON(ctx, resp.Body)
	}
	scanner := bufio.NewScanner(io.LimitReader(resp.Body, maxOpenAIResponseBytes))
	var answer strings.Builder
	for scanner.Scan() {
		// Scanner may still hold complete events after the consumer cancels.
		if err := ctx.Err(); err != nil {
			return "", err
		}
		line, ok := strings.CutPrefix(scanner.Text(), "data:")
		if !ok {
			continue
		}
		line = strings.TrimSpace(line)
		if line == "[DONE]" {
			return completeNexAnswer(answer.String())
		}
		delta, err := nexChoiceContent([]byte(line), true)
		if err != nil {
			return "", err
		}
		if delta == "" {
			continue
		}
		if answer.Len()+len(delta) > 6000 {
			return "", errIncompleteNexReply
		}
		if err := emit(delta); err != nil {
			return "", err
		}
		answer.WriteString(delta)
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", errIncompleteNexReply
}

func completeNexAnswer(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > 6000 {
		return "", errIncompleteNexReply
	}
	return s, nil
}

// Some compatible providers return one JSON response to a stream request.
// Validate the same finish reason before treating it as a completed reply.
func readNexJSON(ctx context.Context, body io.Reader) (string, error) {
	raw, err := io.ReadAll(io.LimitReader(body, maxOpenAIResponseBytes+1))
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if len(raw) > maxOpenAIResponseBytes {
		return "", errIncompleteNexReply
	}
	text, err := nexChoiceContent(raw, false)
	if err != nil {
		return "", err
	}
	return completeNexAnswer(text)
}

func nexChoiceContent(raw []byte, delta bool) (string, error) {
	var chunk struct {
		Error   json.RawMessage `json:"error"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
			Delta struct {
				Content string `json:"content"`
			} `json:"delta"`
			Finish string `json:"finish_reason"`
		} `json:"choices"`
	}
	if json.Unmarshal(raw, &chunk) != nil || (len(chunk.Error) > 0 && string(chunk.Error) != "null") {
		return "", errIncompleteNexReply
	}
	if len(chunk.Choices) == 0 {
		return "", nil // A stream may include a usage-only event.
	}
	choice := chunk.Choices[0]
	if choice.Finish != "" && choice.Finish != "stop" {
		return "", errIncompleteNexReply
	}
	if delta {
		return choice.Delta.Content, nil
	}
	return choice.Message.Content, nil
}
