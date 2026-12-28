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
