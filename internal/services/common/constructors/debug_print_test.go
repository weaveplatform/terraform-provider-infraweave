package constructors

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-log/tflogtest"
)

func TestDebugLogRESTObject(t *testing.T) {
	var buf bytes.Buffer
	ctx := tflogtest.RootLogger(t.Context(), &buf)
	body := struct {
		Input   map[string]any `json:"input"`
		Omitted string         `json:"omitted,omitempty"`
	}{Input: map[string]any{
		"type": "ENVIRONMENT_VARIABLE", "writeOnly": true, "value": "private-value",
		"runtimeConfig": map[string]any{"private-key": "private-token"},
		"files":         []any{map[string]any{"content": "private-content"}},
		"entries":       []any{map[string]any{"value": "private-header"}},
		"hooks":         []string{"private-command"}, "secret_wo": "private-secret",
		"priority": json.Number("9007199254740993"), "unset": nil,
	}}
	before, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	if err := DebugLogRESTObject(ctx, "final request", body); err != nil {
		t.Fatal(err)
	}
	after, err := json.Marshal(body)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("debug logging altered the request")
	}
	if strings.Contains(buf.String(), "private-") {
		t.Fatal("sensitive data in debug output")
	}
	events, err := tflogtest.MultilineJSONDecode(&buf)
	if err != nil || len(events) != 1 {
		t.Fatal(err, len(events))
	}
	event := events[0]
	payload, _ := event["json"].(string)
	if event["@level"] != "debug" || event["@message"] != "final request" ||
		!json.Valid([]byte(payload)) ||
		strings.Contains(payload, "omitted") {
		t.Fatal("unexpected debug event")
	}
	for _, part := range []string{`"input": {`, `"type": "ENVIRONMENT_VARIABLE"`, `"value": "[REDACTED]"`, `"writeOnly": true`, `"priority": 9007199254740993`, `"unset": null`} {
		if !strings.Contains(payload, part) {
			t.Errorf("missing %s", part)
		}
	}
}

type brokenPayload struct{}

func (brokenPayload) MarshalJSON() ([]byte, error) { return nil, errors.New("sensitive error detail") }

func TestDebugLogRESTObjectMarshalError(t *testing.T) {
	var buf bytes.Buffer
	err := DebugLogRESTObject(
		tflogtest.RootLogger(t.Context(), &buf),
		"final request",
		brokenPayload{},
	)
	if err == nil || strings.Contains(err.Error(), "sensitive") || buf.Len() != 0 {
		t.Fatal("expected a sanitized error without a debug event")
	}
}
