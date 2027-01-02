package emailqueue

import "testing"

func TestNamedSender(t *testing.T) {
	for _, tc := range []struct{ from, name, want string }{
		{"tiket@situs.example", "Kajian Uji", `"Kajian Uji" <tiket@situs.example>`},
		{"Nama Lama <tiket@situs.example>", "Kajian Uji", `"Kajian Uji" <tiket@situs.example>`},
		{"Nama Lama <tiket@situs.example>", "", "Nama Lama <tiket@situs.example>"},
		{"tiket@situs.example", "A\" <x@y.z>\r\nBcc: b", "=?utf-8?b?QSIgPHhAeS56Pg0KQmNjOiBi?= <tiket@situs.example>"},
		{"bukan alamat", "Kajian Uji", "bukan alamat"},
	} {
		if got := namedSender(tc.from, tc.name); got != tc.want {
			t.Errorf("namedSender(%q, %q) = %q, want %q", tc.from, tc.name, got, tc.want)
		}
	}
}
