package repositories

import (
	"reflect"
	"testing"

	"eventin/internal/models"
)

func TestJSONBEventLinksScanAndValue(t *testing.T) {
	var links jsonbEventLinks
	if err := links.Scan([]byte(`[{"label":"Materi","url":"https://example.com/materi"}]`)); err != nil {
		t.Fatalf("scan valid json: %v", err)
	}
	want := jsonbEventLinks{{Label: "Materi", URL: "https://example.com/materi"}}
	if !reflect.DeepEqual(links, want) {
		t.Fatalf("got %+v, want %+v", links, want)
	}

	val, err := links.Value()
	if err != nil {
		t.Fatalf("value: %v", err)
	}
	raw, ok := val.([]byte)
	if !ok || string(raw) != `[{"label":"Materi","url":"https://example.com/materi"}]` {
		t.Fatalf("unexpected value: %v", val)
	}

	if err := links.Scan(nil); err != nil {
		t.Fatalf("scan nil: %v", err)
	}
	if len(links) != 0 || links == nil {
		t.Fatalf("expected non-nil empty slice after nil scan, got %#v", links)
	}

	var nilLinks jsonbEventLinks
	emptyVal, err := nilLinks.Value()
	if err != nil {
		t.Fatalf("nil value: %v", err)
	}
	if string(emptyVal.([]byte)) != "[]" {
		t.Fatalf("expected [], got %s", emptyVal)
	}

	if err := links.Scan([]byte(`{invalid`)); err == nil {
		t.Fatal("expected error for invalid json")
	}
	_ = models.EventLink{}
}
