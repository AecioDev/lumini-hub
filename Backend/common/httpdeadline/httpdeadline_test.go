package httpdeadline

import "testing"

func TestIsMailTest(t *testing.T) {
	for _, tc := range []struct {
		method, path string
		want         bool
	}{
		{"POST", "/api/system-settings/email/test", true},
		{"POST", "/api/company-email-configs/by-company/3/test", true},
		{"PUT", "/api/system-settings/email", false},
		{"GET", "/api/system-settings/email/test", false},
		{"POST", "/api/users", false},
		{"POST", "/api/company-email-configs/by-company/3", false},
	} {
		if got := IsMailTest(tc.method, tc.path); got != tc.want {
			t.Errorf("%s %s: %v", tc.method, tc.path, got)
		}
	}
}
