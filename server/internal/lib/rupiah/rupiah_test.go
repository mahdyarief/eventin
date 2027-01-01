package rupiah

import "testing"

func TestFormat(t *testing.T) {
	for amount, want := range map[int]string{
		0: "Gratis", 500: "Rp500", 50_000: "Rp50.000", 2_147_483_647: "Rp2.147.483.647",
	} {
		if got := Format(amount); got != want {
			t.Errorf("Format(%d) = %q, want %q", amount, got, want)
		}
	}
}
