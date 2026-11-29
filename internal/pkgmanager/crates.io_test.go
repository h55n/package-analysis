package pkgmanager

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type cratesResponseTransport struct {
	status int
	body   string
}

func (tr cratesResponseTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: tr.status,
		Body:       io.NopCloser(strings.NewReader(tr.body)),
		Header:     make(http.Header),
		Request:    req,
	}, nil
}

func TestGetCratesLatest(t *testing.T) {
	for _, tt := range []struct {
		name        string
		status      int
		body        string
		wantVersion string
		wantErr     bool
	}{
		{name: "missing crate", status: http.StatusNotFound, body: `{"errors":[{"detail":"Not Found"}]}`},
		{name: "empty versions", status: http.StatusOK, body: `{"versions":[]}`},
		{name: "null versions", status: http.StatusOK, body: `{"versions":null}`},
		{name: "missing versions", status: http.StatusOK, body: `{}`},
		{name: "latest version", status: http.StatusOK, body: `{"versions":[{"num":"2.0.0"},{"num":"1.0.0"}]}`, wantVersion: "2.0.0"},
		{name: "invalid response", status: http.StatusOK, body: `not json`, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			old := http.DefaultTransport
			http.DefaultTransport = cratesResponseTransport{status: tt.status, body: tt.body}
			t.Cleanup(func() { http.DefaultTransport = old })
			got, err := getCratesLatest("test-crate")
			if (err != nil) != tt.wantErr {
				t.Fatalf("getCratesLatest() error = %v, want error %v", err, tt.wantErr)
			}
			if got != tt.wantVersion {
				t.Errorf("getCratesLatest() = %q, want %q", got, tt.wantVersion)
			}
		})
	}
}
