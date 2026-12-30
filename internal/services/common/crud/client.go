package crud

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/weaveplatform/infraweave/pkg/sdk"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
	resterrors "github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/errors/rest"
)

type (
	Client    struct{ SDK *sdk.Client }
	Operation struct{ Name, Method, Path, Fields string }
	Contract  struct {
		Type                         string
		Create, Read, Update, Delete Operation
	}
)

// Bind accepts the configured Infraweave SDK client and reports an unexpected provider data type.
func (c *Client) Bind(data any, d *diag.Diagnostics) {
	if data == nil {
		return
	}
	var ok bool
	c.SDK, ok = data.(*sdk.Client)
	if !ok {
		d.AddError("Unexpected provider client", "Expected an Infraweave SDK client.")
	}
}

var missing = resterrors.ErrNotFound

const (
	errTransport = resterrors.LocalError("transport or authentication error")
	errStatus    = resterrors.LocalError("unexpected status")
)

// call sends one authenticated request under /api/v1 and decodes JSON without losing numeric precision.
func (c Client) call(ctx context.Context, method, path string, body any) (any, error) {
	if c.SDK == nil {
		return nil, fmt.Errorf(
			"REST client: %w",
			resterrors.LocalError("missing Infraweave client"),
		)
	}
	if !strings.HasPrefix(path, "/") || strings.ContainsAny(path, "{}") {
		return nil, fmt.Errorf("REST client: %w", resterrors.LocalError("incomplete REST path"))
	}
	res, e := c.SDK.Do(ctx, method, sdk.APIPrefix+path, body)
	if e != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("request canceled: %w", ctx.Err())
		}
		if res == nil {
			return nil, fmt.Errorf(
				"%s request to Infraweave failed: %w",
				method, errTransport,
			)
		}
		if resterrors.IsNotFound(e) {
			return nil, missing
		}
		return nil, fmt.Errorf(
			"REST request: %w",
			resterrors.ForRequest(resterrors.StatusError(res.Status), method, path),
		)
	}
	if method == http.MethodGet && res.Status == http.StatusAccepted {
		return nil, fmt.Errorf("REST client: %w", resterrors.StatusError(http.StatusAccepted))
	}
	if res.Status < http.StatusOK || res.Status >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("%w %d", errStatus, res.Status)
	}
	if len(res.Body) == 0 {
		return nil, nil //nolint:nilnil // A successful 204 response has no JSON body.
	}
	var data any
	dec := json.NewDecoder(bytes.NewReader(res.Body))
	dec.UseNumber()
	if dec.Decode(&data) != nil {
		return nil, fmt.Errorf(
			"REST client: %w",
			resterrors.LocalError("invalid REST response JSON"),
		)
	}
	return data, nil
}

// pages collects results across cursor pages and rejects repeated cursors.
func (c Client) pages(ctx context.Context, path string) ([]any, error) {
	var all []any
	cursor := ""
	seen := map[string]bool{}
	for {
		p := path
		if cursor != "" {
			p += "?" + constants.CursorParameter + "=" + url.QueryEscape(cursor)
		}
		data, e := c.call(ctx, http.MethodGet, p, nil)
		if e != nil {
			return nil, e
		}
		if items, ok := data.([]any); ok {
			return append(all, items...), nil
		}
		page := obj(data)
		items, ok := page[constants.ItemsField].([]any)
		if !ok {
			return nil, fmt.Errorf(
				"REST client: %w",
				resterrors.LocalError("expected REST collection"),
			)
		}
		all = append(all, items...)
		cursor = str(page[constants.NextCursorField])
		if cursor == "" {
			return all, nil
		}
		if seen[cursor] {
			return nil, fmt.Errorf(
				"REST client: %w",
				resterrors.LocalError("repeated pagination cursor"),
			)
		}
		seen[cursor] = true
	}
}
