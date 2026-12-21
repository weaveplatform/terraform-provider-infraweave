package provider

import "testing"

func TestSchemas(t *testing.T) {
	if len(resourceSchemas) != 57 || len(datasourceSchemas) != 62 {
		t.Fatal("incomplete inventory")
	}
	for n, f := range resourceSchemas {
		if d := f().ValidateImplementation(t.Context()); d.HasError() {
			t.Errorf("%s: %v", n, d)
		}
	}
	for n, f := range datasourceSchemas {
		if d := f().ValidateImplementation(t.Context()); d.HasError() {
			t.Errorf("%s: %v", n, d)
		}
	}
}
