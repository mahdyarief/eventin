package totp

import (
	"encoding/base32"
	"testing"
	"time"
)

// rfcSecret is the RFC 6238 Appendix B SHA-1 seed "12345678901234567890".
var rfcSecret = base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString([]byte("12345678901234567890"))

// The RFC lists 8-digit values; a 6-digit code is their last six digits.
func TestCodeMatchesRFC6238Vectors(t *testing.T) {
	vectors := []struct {
		unix int64
		want string
	}{
		{59, "287082"},
		{1111111109, "081804"},
		{1111111111, "050471"},
		{1234567890, "005924"},
		{2000000000, "279037"},
		{20000000000, "353130"},
	}
	for _, v := range vectors {
		got, err := Code(rfcSecret, time.Unix(v.unix, 0))
		if err != nil || got != v.want {
			t.Errorf("Code(%d) = %q, %v; want %q", v.unix, got, err, v.want)
		}
	}
}

func TestVerifyAcceptsOneStepOfSkewOnly(t *testing.T) {
	now := time.Unix(1111111111, 0)
	code, _ := Code(rfcSecret, now)
	cases := map[string]struct {
		at   time.Time
		want bool
	}{
		"same step":       {now, true},
		"one step later":  {now.Add(Step), true},
		"one step before": {now.Add(-Step), true},
		"expired":         {now.Add(2 * Step), false},
		"not yet valid":   {now.Add(-2 * Step), false},
	}
	for name, c := range cases {
		if got := Verify(rfcSecret, code, c.at); got != c.want {
			t.Errorf("%s: Verify = %v, want %v", name, got, c.want)
		}
	}
	if Verify(rfcSecret, "000000", now) && code != "000000" {
		t.Error("wrong code accepted")
	}
	if Verify("not base32!", code, now) {
		t.Error("bad secret accepted")
	}
}

func TestNewSecretRoundTrips(t *testing.T) {
	secret, err := NewSecret()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	code, err := Code(secret, now)
	if err != nil || !Verify(secret, code, now) {
		t.Fatalf("fresh secret does not verify its own code: %q %v", code, err)
	}
}

func TestPayloadRoundTripAndExpiry(t *testing.T) {
	token, code, ok := ParsePayload(Payload("abc_-XYZ", "123456"))
	if !ok || token != "abc_-XYZ" || code != "123456" {
		t.Fatalf("ParsePayload = %q %q %v", token, code, ok)
	}
	for _, bad := range []string{"", "abc", ".123456", "abc.12345", "abc.1234567"} {
		if _, _, ok := ParsePayload(bad); ok {
			t.Errorf("ParsePayload(%q) accepted", bad)
		}
	}
	if got := ExpiresIn(time.Unix(61, 0)); got != 29*time.Second {
		t.Errorf("ExpiresIn = %v, want 29s", got)
	}
}

func TestExpiresInSecondsBounds(t *testing.T) {
	cases := []struct {
		name string
		at   time.Time
		want int
	}{
		{"step start", time.Unix(60, 0), 30},
		{"just after step start", time.Unix(60, 1), 30},
		{"one second elapsed", time.Unix(61, 0), 29},
		{"just over one second left", time.Unix(88, 999_999_999), 2},
		{"exact one second left", time.Unix(89, 0), 1},
		{"just over half second left", time.Unix(89, 499_999_999), 1},
		{"exact half second left", time.Unix(89, 500_000_000), 1},
		{"just under half second left", time.Unix(89, 500_000_001), 1},
		{"last nanosecond of step", time.Unix(89, 999_999_999), 1},
		{"before epoch boundary", time.Unix(-1, 500_000_001), 1},
	}
	for _, c := range cases {
		if got := ExpiresInSeconds(c.at); got != c.want {
			t.Errorf("%s (%v): ExpiresInSeconds = %d, want %d", c.name, c.at, got, c.want)
		}
	}
	// Sweep every millisecond across a full 30-second window.
	base := time.Unix(60, 0)
	for ms := range int64(Step / time.Millisecond) {
		at := base.Add(time.Duration(ms) * time.Millisecond)
		if got := ExpiresInSeconds(at); got < 1 || got > int(Step/time.Second) {
			t.Fatalf("ms=%d (%v): ExpiresInSeconds = %d, want [1, 30]", ms, at, got)
		}
	}
}
