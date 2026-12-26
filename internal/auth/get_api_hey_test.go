package auth

import (
	"errors"
	"net/http"
	"testing"
)

func TestGetAPIKey(t *testing.T) {
	tests := map[string]struct {
		headers   http.Header
		wantKey   string
		wantErr   error
		expectErr bool
	}{
		"valid ApiKey": {
			headers: http.Header{"Authorization": []string{"ApiKey my-secret-key"}},
			wantKey: "my-secret-key",
		},
		"no auth header": {
			headers:   http.Header{},
			wantErr:   ErrNoAuthHeaderIncluded,
			expectErr: true,
		},
		"wrong prefix": {
			headers:   http.Header{"Authorization": []string{"Bearer my-secret-key"}},
			expectErr: true,
		},
		"missing key": {
			headers:   http.Header{"Authorization": []string{"ApiKey"}},
			expectErr: true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := GetAPIKey(tc.headers)

			if tc.expectErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.wantKey {
				t.Fatalf("expected: %#v, got: %#v", tc.wantKey, got)
			}
		})
	}
}
