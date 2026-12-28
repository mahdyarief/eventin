package dtos

import "testing"

func TestAdminUserCreateNormalize(t *testing.T) {
	cases := []struct {
		name string
		in   AdminUserCreate
		ok   bool
	}{
		{"valid", AdminUserCreate{Name: " Budi ", Email: " budi@example.com ", Password: "12345678"}, true},
		{"blank name", AdminUserCreate{Name: "  ", Email: "budi@example.com", Password: "12345678"}, false},
		{"bad email", AdminUserCreate{Name: "Budi", Email: "budi", Password: "12345678"}, false},
		{"display-name email", AdminUserCreate{Name: "Budi", Email: "Budi <budi@example.com>", Password: "12345678"}, false},
		{"short password", AdminUserCreate{Name: "Budi", Email: "budi@example.com", Password: "1234567"}, false},
	}
	for _, tc := range cases {
		err := tc.in.Normalize()
		if (err == nil) != tc.ok {
			t.Errorf("%s: err = %v, want ok=%v", tc.name, err, tc.ok)
		}
	}
	dto := AdminUserCreate{Name: " Budi ", Email: " budi@example.com ", Password: "12345678"}
	_ = dto.Normalize()
	if dto.Name != "Budi" || dto.Email != "budi@example.com" {
		t.Fatalf("not trimmed: %+v", dto)
	}
}
