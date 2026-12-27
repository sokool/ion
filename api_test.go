package ion_test

import (
	"os"
	"strings"
	"testing"

	"github.com/sokool/ion"
)

func TestAPIFromURL_hidesCredentials(t *testing.T) {
	_, err := ion.APIFromURL("bearer:secret-key@api.example.com")
	if err == nil || strings.Contains(err.Error(), "secret-key") {
		t.Fatalf("APIFromURL() error = %v, want an error without the key", err)
	}
}

func TestNewDomainPanic(t *testing.T) {
	os.Setenv("ABC_URL", "tcp://onet.pl?Cache=24h&MaxRequestsPerSecond=32.2")
	if _, err := ion.NewAPI("ABC_URL"); err != nil {
		t.Fatalf("NewDomain: %s", err)
	}
}
