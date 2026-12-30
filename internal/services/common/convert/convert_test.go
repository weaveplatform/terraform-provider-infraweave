package convert

import (
	"encoding/json"
	"math/big"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestScalarPresence(t *testing.T) {
	if FrameworkToRESTString(types.StringNull()) != nil ||
		FrameworkToRESTBool(types.BoolUnknown()) != nil ||
		FrameworkToRESTNumber(types.NumberNull()) != nil {
		t.Fatal("unset field became a value")
	}
	if FrameworkToRESTString(types.StringValue("")) != "" ||
		FrameworkToRESTBool(types.BoolValue(false)) != false {
		t.Fatal("lost explicit empty value")
	}
	if FrameworkToRESTNumber(types.NumberValue(big.NewFloat(0.125))) != json.Number("0.125") {
		t.Fatal("lost precision")
	}
	if StringPointer(types.StringUnknown()) != nil || BoolPointer(types.BoolNull()) != nil {
		t.Fatal("expected nil pointer")
	}
	if *StringPointer(types.StringValue("")) != "" || *BoolPointer(types.BoolValue(false)) {
		t.Fatal("lost known zero")
	}
	if !RESTToFrameworkString(nil).IsNull() || !RESTToFrameworkBool(nil).IsNull() {
		t.Fatal("expected null SDK result")
	}
}

func TestStringCollections(t *testing.T) {
	ctx := t.Context()
	var d diag.Diagnostics
	for _, values := range [][]string{nil, {}, {"a", "b"}} {
		list := RESTToFrameworkStringList(ctx, values, &d)
		set := RESTToFrameworkStringSet(ctx, values, &d)
		gotList := FrameworkToRESTStringList(ctx, list, &d)
		gotSet := FrameworkToRESTStringSet(ctx, set, &d)
		if values == nil {
			if gotList != nil || gotSet != nil {
				t.Fatal("null became empty")
			}
		} else if gotList == nil || gotSet == nil || !reflect.DeepEqual(values, *gotList) || !reflect.DeepEqual(values, *gotSet) {
			t.Fatalf("failed roundtrip %v", values)
		}
	}
	if d.HasError() {
		t.Fatal(d)
	}
}

func TestStateAndNestedCollections(t *testing.T) {
	var d diag.Diagnostics
	s := State{Context: t.Context(), Diagnostics: &d, Remote: object{
		"id": "remote", "enabled": false, "priority": json.Number("0"),
		"labels": []any{"dev", "qa"}, "meta": object{"a": "one"},
		"items":    []any{object{"space": object{"id": "test"}, "enabled": true}},
		"settings": object{"enabled": false},
	}}
	if got := s.RESTToFrameworkString(
		"id",
		types.StringValue("configured"),
	); got.ValueString() != "configured" {
		t.Fatal(got)
	}
	if got := s.RESTToFrameworkBool(
		"enabled",
		types.BoolUnknown(),
	); got.IsNull() ||
		got.ValueBool() {
		t.Fatal(got)
	}
	if got := s.RESTToFrameworkNumber(
		"priority",
		types.NumberUnknown(),
	); got.ValueBigFloat().
		Sign() !=
		0 {
		t.Fatal(got)
	}
	s.Refresh = true
	if got := s.RESTToFrameworkString(
		"id",
		types.StringValue("configured"),
	); got.ValueString() != "remote" {
		t.Fatal(got)
	}
	if got := s.RESTToFrameworkString("missing", types.StringUnknown()); !got.IsNull() {
		t.Fatal(got)
	}
	labels := s.RESTToFrameworkSet("labels", types.SetNull(types.StringType))
	if len(FrameworkToRESTSet(labels).([]any)) != 2 {
		t.Fatal(labels)
	}
	meta := s.RESTToFrameworkMap("meta", types.MapNull(types.StringType))
	if FrameworkToRESTMap(meta).(object)["a"] != "one" {
		t.Fatal(meta)
	}
	shape := types.ObjectType{
		AttrTypes: map[string]attr.Type{"space_id": types.StringType, "enabled": types.BoolType},
	}
	list := s.RESTToFrameworkList("items", types.ListNull(shape))
	settings := s.RESTToFrameworkObject("settings", types.ObjectNull(shape.AttrTypes))
	if d.HasError() {
		t.Fatal(d)
	}
	if !reflect.DeepEqual(
		FrameworkToRESTList(list),
		[]any{object{"space_id": "test", "enabled": true}},
	) {
		t.Fatal(list)
	}
	if FrameworkToRESTObject(settings).(object)["enabled"] != false {
		t.Fatal(settings)
	}
}

func TestMalformedResponsePreservesStateAndRedacts(t *testing.T) {
	var d diag.Diagnostics
	s := State{
		Context:     t.Context(),
		Refresh:     true,
		Diagnostics: &d,
		Remote:      object{"priority": "private-value", "secret": "masked"},
	}
	if s.RESTToFrameworkString("secret", types.StringValue("existing")).
		ValueString() !=
		"existing" {
		t.Fatal("lost secret")
	}
	old := types.NumberValue(big.NewFloat(3))
	if !s.RESTToFrameworkNumber("priority", old).Equal(old) || !d.HasError() {
		t.Fatal("malformed number accepted")
	}
	if strings.Contains(d[0].Detail(), "private-value") {
		t.Fatal("wire value leaked")
	}
}

func TestNestedNullValues(t *testing.T) {
	for _, value := range []attr.Value{
		types.ObjectNull(map[string]attr.Type{}), types.NumberUnknown(), types.ListNull(types.StringType),
		types.SetUnknown(types.StringType), types.MapNull(types.StringType),
	} {
		if got := field(value); got != nil {
			t.Errorf("%s serialized as %v", value.Type(t.Context()), got)
		}
	}
	if BoolPointer(types.BoolNull()) != nil {
		t.Error("null bool should remain unset")
	}
}
