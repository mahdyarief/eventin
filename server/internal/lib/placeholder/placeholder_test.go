package placeholder

import "testing"

func TestValidate(t *testing.T) {
	allowed := map[string]bool{"name": true, "price": true}
	for input, ok := range map[string]bool{
		"Halo {{name}}, HTM {{ price }}": true,
		"Tanpa variabel :} {":            true,
		"Halo {{nama}}":                  false,
		"Halo {nama}":                    false,
		"Halo {name}":                    false,
		"Halo {{name}} di { lokasi }":    false,
		"Halo {name}}":                   false,
	} {
		if err := Validate(input, allowed); (err == nil) != ok {
			t.Errorf("Validate(%q) = %v, want ok=%v", input, err, ok)
		}
	}
}
