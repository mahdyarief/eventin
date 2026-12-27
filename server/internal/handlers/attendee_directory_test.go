package handlers

import "testing"

func TestParseDirectoryPagination(t *testing.T) {
	limit, offset, err := parseDirectoryPagination("", "")
	if err != nil || limit != defaultDirectoryLimit || offset != 0 {
		t.Fatalf("defaults: limit=%d offset=%d err=%v", limit, offset, err)
	}

	limit, offset, err = parseDirectoryPagination("500", "25")
	if err != nil || limit != maxDirectoryLimit || offset != 25 {
		t.Fatalf("clamp max: limit=%d offset=%d err=%v", limit, offset, err)
	}

	if _, _, err := parseDirectoryPagination("0", "0"); err == nil {
		t.Fatal("expected error for limit=0")
	}
	if _, _, err := parseDirectoryPagination("abc", "0"); err == nil {
		t.Fatal("expected error for non-numeric limit")
	}
	if _, _, err := parseDirectoryPagination("10", "-1"); err == nil {
		t.Fatal("expected error for negative offset")
	}
}

func TestParseDirectoryEventID(t *testing.T) {
	id, err := parseDirectoryEventID("")
	if err != nil || id != nil {
		t.Fatalf("empty event id: id=%v err=%v", id, err)
	}
	if _, err := parseDirectoryEventID("not-a-uuid"); err == nil {
		t.Fatal("expected error for invalid uuid")
	}
	if _, err := parseDirectoryEventID("00000000-0000-0000-0000-000000000000"); err == nil {
		t.Fatal("expected error for nil uuid")
	}
}
