// Package constructors provides shared request construction helpers.
package constructors

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
)

var (
	errSerialize = errors.New("could not serialize the REST request for debug logging")
	errDecode    = errors.New("could not decode the REST request for debug logging")
	errFormat    = errors.New("could not format the REST request for debug logging")
)

// DebugLogRESTObject logs the serialized request body after applying JSON tags
// and omitempty rules. Redaction operates on a copy and never changes the request.
func DebugLogRESTObject(ctx context.Context, message string, body any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		// MarshalJSON errors can contain credentials supplied by the caller.
		return errSerialize
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return errDecode
	}
	pretty, err := json.MarshalIndent(redact("", value), "", "    ")
	if err != nil {
		return errFormat
	}
	tflog.Debug(ctx, message, map[string]any{constants.LogFieldJSON: "\n" + string(pretty)})
	return nil
}

// redact hides opaque payloads as a unit, including user-controlled map keys.
// Preserve structural fields, nulls, flags and numeric settings for debugging.
func redact(key string, value any) any {
	const masked = "[REDACTED]"
	if value == nil {
		return nil
	}
	normalized := strings.ToLower(strings.ReplaceAll(key, "_", ""))
	switch normalized {
	case "value",
		"content",
		"parameters",
		"config",
		"runtimeconfig",
		"providerconfig",
		"importstate",
		"secret",
		"privatekey",
		"csr",
		"apikey",
		"token",
		"password",
		"headers",
		"environment",
		"variables",
		"claimmappings",
		"oidcclaimmappings":
		return masked
	}
	if strings.HasSuffix(normalized, "wo") || strings.HasSuffix(normalized, "token") ||
		strings.HasSuffix(normalized, "secret") ||
		strings.HasSuffix(normalized, "password") {
		return masked
	}
	switch v := value.(type) {
	case map[string]any:
		for k, child := range v {
			v[k] = redact(k, child)
		}
	case []any:
		for i, child := range v {
			v[i] = redact("", child)
		}
	case string:
		// Free-form text, URLs, shell commands and file paths may embed secrets.
		switch normalized {
		case "type", "runtype", "provider", "workflowtool":
			return v
		}
		return masked
	}
	return value
}
