package domain

import (
	"encoding/json"
	"testing"
)

func TestLayoutBookLifecycle(t *testing.T) {
	engine := NewLayoutBook()
	if err := engine.OpenAisle(); err != nil {
		t.Fatal(err)
	}
	if err := engine.RegisterBin(LayoutBookRecord{ID: "primary", Quantity: 4, Labels: map[string]string{"zone": "a"}}); err != nil {
		t.Fatal(err)
	}
	if err := engine.AllocateBin("primary", 3); err != nil {
		t.Fatal(err)
	}
	if err := engine.ReleaseBin("primary", 2); err != nil {
		t.Fatal(err)
	}
	if got := engine.CountCapacity(); got != 5 {
		t.Fatalf("count = %d; want 5", got)
	}
	if err := engine.CloseAisle(); err != nil {
		t.Fatal(err)
	}
}

func TestLayoutBookPrioritiesAndExport(t *testing.T) {
	engine := NewLayoutBook()
	_ = engine.RegisterBin(LayoutBookRecord{ID: "low", Quantity: 1})
	_ = engine.RegisterBin(LayoutBookRecord{ID: "high", Quantity: 2})
	if err := engine.PrioritizeBin("high", 9); err != nil {
		t.Fatal(err)
	}
	values := engine.List()
	if len(values) != 2 || values[0].ID != "high" {
		t.Fatalf("unexpected order: %#v", values)
	}
	values[0].Labels = map[string]string{"changed": "yes"}
	data, err := engine.ExportLayout()
	if err != nil || !json.Valid(data) {
		t.Fatalf("invalid export: %s, %v", data, err)
	}
}

func TestLayoutBookRejectsInvalidOperations(t *testing.T) {
	engine := NewLayoutBook()
	if err := engine.RegisterBin(LayoutBookRecord{}); err == nil {
		t.Fatal("expected blank id error")
	}
	if err := engine.RegisterBin(LayoutBookRecord{ID: "one", Quantity: 1}); err != nil {
		t.Fatal(err)
	}
	if err := engine.RegisterBin(LayoutBookRecord{ID: "one"}); err == nil {
		t.Fatal("expected duplicate error")
	}
	if err := engine.ReleaseBin("one", 2); err == nil {
		t.Fatal("expected insufficient quantity error")
	}
	if err := engine.PrioritizeBin("missing", 1); err == nil {
		t.Fatal("expected missing record error")
	}
}
