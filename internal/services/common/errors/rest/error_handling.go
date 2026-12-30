// Package rest translates Infraweave REST failures into Terraform diagnostics.
package rest

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/weaveplatform/infraweave/pkg/sdk"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
)

// ErrNotFound represents an absent object confirmed by a REST problem or collection lookup.
var ErrNotFound = errors.New("resource not found")

// StatusError retains a response status without retaining the response payload.
type StatusError int

// Error describes the HTTP failure without exposing request or response bodies.
func (e StatusError) Error() string {
	return fmt.Sprintf("Infraweave returned HTTP %d (%s)", e, http.StatusText(int(e)))
}

// IsNotFound rejects ambiguous HTTP 404 responses from proxies and unavailable routes.
func IsNotFound(err error) bool {
	var p sdk.NotFound
	return errors.Is(err, ErrNotFound) || errors.As(err, &p) && p.Status == http.StatusNotFound
}

// statusCode recovers the HTTP status from a typed SDK problem or the generic REST client.
func statusCode(err error) int {
	var raw *sdk.HTTPError
	var status StatusError
	switch {
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound
	case errors.As(err, &status):
		return int(status)
	case errors.As(err, &raw):
		return raw.Status
	}
	if problem, ok := sdk.AsProblem(err); ok {
		return problem.Status
	}
	return 0
}

type diagnostic struct {
	diag.Diagnostic
	status int
}

type forbidden struct{ action string }

func (e forbidden) Error() string { return StatusError(http.StatusForbidden).Error() }
func (e forbidden) Unwrap() error { return StatusError(http.StatusForbidden) }

// ForRequest identifies the permission for a runtime-selected route without retaining its URL.
func ForRequest(err error, method, target string) error {
	if statusCode(err) != http.StatusForbidden {
		return err
	}
	route, _, _ := strings.Cut(target, "?")
	for pattern, action := range alternateActions {
		if ok, _ := path.Match(pattern, method+" "+route); ok {
			return forbidden{action}
		}
	}
	return err
}

// RetryableRead limits consistency retries to transient failures of a post-write GET.
func RetryableRead(d diag.Diagnostic) bool {
	e, ok := d.(diagnostic)
	if !ok {
		return false
	}
	switch e.status {
	case http.StatusAccepted, http.StatusNotFound, http.StatusRequestTimeout, http.StatusConflict,
		http.StatusLocked, http.StatusTooManyRequests, http.StatusInternalServerError,
		http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

// LocalError is a provider-authored diagnostic safe to display without API payloads.
type LocalError string

func (e LocalError) Error() string { return string(e) }

// Dependency prevents a missing prerequisite from being mistaken for a missing target.
func Dependency(err error) error {
	if IsNotFound(err) {
		return StatusError(http.StatusNotFound)
	}
	return err
}

type response interface {
	*resource.CreateResponse | *resource.ReadResponse | *resource.UpdateResponse | *resource.DeleteResponse
}

// HandleRESTError applies lifecycle-specific state handling before reporting a failure.
// A Read invoked by Create or Update must retain its seed while the write propagates.
func HandleRESTError[T response](
	ctx context.Context,
	err error,
	resp T,
	operation string,
	permissions []string,
) {
	if err == nil {
		return
	}
	var d *diag.Diagnostics
	switch r := any(resp).(type) {
	case *resource.CreateResponse:
		d = &r.Diagnostics
	case *resource.UpdateResponse:
		d = &r.Diagnostics
	case *resource.ReadResponse:
		if operation == constants.TfOperationRead && IsNotFound(err) {
			tflog.Warn(ctx, "Infraweave resource not found, removing from Terraform state")
			r.State.RemoveResource(ctx)
			return
		}
		d = &r.Diagnostics
	case *resource.DeleteResponse:
		if operation == constants.TfOperationDelete && IsNotFound(err) {
			tflog.Info(ctx, "Infraweave resource already deleted")
			return
		}
		d = &r.Diagnostics
	}
	Report(ctx, err, d, operation, permissions)
}

// Report adds a diagnostic without changing state, including for failed dependency lookups.
func Report(
	ctx context.Context,
	err error,
	d *diag.Diagnostics,
	operation string,
	permissions []string,
) {
	status := statusCode(err)
	fields := map[string]any{constants.LogFieldOperation: operation, "http_status": status}
	summary := "Infraweave " + operation + " failed"
	detail := "The REST request failed. Check connectivity and the configured endpoint."
	if status != 0 {
		detail = StatusError(status).Error() + "."
	}
	switch status {
	case http.StatusUnauthorized:
		detail += " Check the configured token or API key credentials."
	case http.StatusForbidden:
		detail += " Check access to the target and whether the feature is enabled."
		var override forbidden
		if errors.As(err, &override) {
			permissions = []string{override.action}
		}
		if len(permissions) > 0 {
			detail += " Required API action: " + strings.Join(permissions, ", ") + "."
		}
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		detail += " Check the request configuration."
	case http.StatusNotFound:
		if !IsNotFound(err) {
			detail += " The API did not confirm a missing resource. Check endpoint availability."
		}
	case http.StatusConflict, http.StatusLocked:
		detail += " Check for conflicting changes or locks."
	case http.StatusTooManyRequests:
		detail += " The API rate limit was exceeded."
	case http.StatusNotImplemented:
		detail += " This operation is unavailable on the configured server."
	case 0:
		var local LocalError
		switch {
		case errors.As(err, &local):
			detail = local.Error()
		case errors.Is(err, context.Canceled):
			detail = context.Canceled.Error()
		case errors.Is(err, context.DeadlineExceeded):
			detail = context.DeadlineExceeded.Error()
		}
	}
	tflog.Warn(ctx, summary, fields)
	d.Append(diagnostic{diag.NewErrorDiagnostic(summary, detail), status})
}
