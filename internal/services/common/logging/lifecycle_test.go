package logging

import (
	"bytes"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflogtest"
)

func TestOperationIsolation(t *testing.T) {
	var buf bytes.Buffer
	ctx := tflogtest.RootLogger(t.Context(), &buf)
	op := Start(ctx, "resource", "environment_variable", "MapState")
	op.Target(types.StringValue("stack/example/TEST"))
	op.Finish(&diag.Diagnostics{})
	var d diag.Diagnostics
	d.AddError("sensitive-summary", "sensitive-detail")
	failed := Start(ctx, "data source", "space", "Read")
	failed.Target(types.StringUnknown())
	failed.Finish(&d)
	if strings.Contains(buf.String(), "sensitive-") {
		t.Fatal("diagnostic content leaked")
	}
	events, e := tflogtest.MultilineJSONDecode(&buf)
	if e != nil {
		t.Fatal(e)
	}
	for _, event := range events {
		if event["kind"] == "data source" && event["id"] != nil {
			t.Fatal("ID leaked between invocations")
		}
	}
	last := events[len(events)-1]
	if last["@level"] != "error" || last["error_count"] != float64(1) {
		t.Fatalf("unexpected failure log: %v", last)
	}
}

func TestMappingOutcomes(t *testing.T) {
	var buf bytes.Buffer
	ctx := tflogtest.RootLogger(t.Context(), &buf)
	SkipState(ctx, "data source", "space")
	var d diag.Diagnostics
	d.AddError("private-summary", "private-detail")
	for _, action := range []string{"Construct", "MapState"} {
		op := Start(ctx, "resource", "environment_variable", action)
		op.Finish(&d)
	}
	if strings.Contains(buf.String(), "private-") || strings.Contains(buf.String(), "Finished") {
		t.Fatal("failed operation exposed details or reported success")
	}
	events, err := tflogtest.MultilineJSONDecode(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 5 || events[0]["operation"] != "MapState" ||
		!strings.Contains(events[0]["@message"].(string), "Skipping") {
		t.Fatalf("unexpected events %v", events)
	}
	for i, action := range []string{"Construct", "MapState"} {
		e := events[2+i*2]
		if e["operation"] != action || e["@level"] != "error" ||
			e["type_name"] != "infraweave_environment_variable" {
			t.Fatalf("unexpected event %v", e)
		}
	}
}
