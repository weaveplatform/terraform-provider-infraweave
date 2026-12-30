package rest

import (
	"bytes"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-log/tflogtest"

	"github.com/weaveplatform/infraweave/pkg/sdk"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
)

func TestPermissionDiagnostics(t *testing.T) {
	for _, tc := range []struct{ target, want string }{
		{"/stacks/demo/disable", "STACK_DISABLE"},
		{"/stacks/demo/enable", "STACK_ENABLE"},
		{"/contexts/ctx/configs", "CONTEXT_UPDATE"},
		{"/stack-role-bindings", "STACK_MANAGE"},
		{"/worker-pools/pool/reset", "WORKER_POOL_RESET"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			var logs bytes.Buffer
			ctx := tflogtest.RootLogger(t.Context(), &logs)
			resp := &resource.UpdateResponse{}
			err := ForRequest(
				StatusError(http.StatusForbidden),
				http.MethodPost,
				tc.target+"?secret=private",
			)
			HandleRESTError(ctx, err, resp, constants.TfOperationUpdate, []string{"STACK_ENABLE"})
			if !resp.Diagnostics.HasError() {
				t.Fatal("expected a permission error")
			}
			detail := resp.Diagnostics.Errors()[0].Detail()
			if !strings.Contains(detail, tc.want) ||
				strings.Contains(logs.String()+detail, "private") {
				t.Fatal("wrong permission or leaked request data")
			}
		})
	}
}

func TestDeleteMissing(t *testing.T) {
	missing := sdk.NotFound{Problem: sdk.Problem{Status: 404}}
	for _, tc := range []struct {
		err    error
		failed bool
	}{
		{missing, false},
		{ErrNotFound, false},
		{Dependency(missing), true},
		{StatusError(404), true},
		{&sdk.HTTPError{Status: 404}, true},
		{StatusError(403), true},
	} {
		var resp resource.DeleteResponse
		HandleRESTError(t.Context(), tc.err, &resp, constants.TfOperationDelete, nil)
		if resp.Diagnostics.HasError() != tc.failed {
			t.Errorf("%T: %v", tc.err, resp.Diagnostics)
		}
	}
}

func TestSafeErrorDetails(t *testing.T) {
	for _, err := range []error{
		sdk.Forbidden{Problem: sdk.Problem{Status: 403, Detail: "private"}},
		&sdk.HTTPError{Status: 401, Body: []byte("private")},
		errors.New("private"),
	} {
		var logs bytes.Buffer
		var resp resource.CreateResponse
		HandleRESTError(
			tflogtest.RootLogger(t.Context(), &logs),
			err,
			&resp,
			constants.TfOperationCreate,
			nil,
		)
		if !resp.Diagnostics.HasError() ||
			strings.Contains(resp.Diagnostics.Errors()[0].Detail()+logs.String(), "private") {
			t.Fatal("expected a sanitized failure")
		}
	}
}
