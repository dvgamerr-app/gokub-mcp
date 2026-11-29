package tools

import "testing"

func TestGetSymbolsLimitCanBeOmitted(t *testing.T) {
	schema := NewSymbolsTool().InputSchema.(map[string]any)
	if required, _ := schema["required"].([]string); len(required) != 0 {
		t.Fatalf("get_symbols should accept an empty arguments object, requires %v", required)
	}
	properties := schema["properties"].(map[string]any)
	limit := properties["limit"].(map[string]any)
	if limit["default"] != float64(40) {
		t.Fatalf("default symbol limit = %v, want 40", limit["default"])
	}
}
