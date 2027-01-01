package ion_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	. "github.com/sokool/ion"
)

// A call is logged under the name as a tag, with no colon left before it.
func TestEndpoint_LogTag(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{}`))
	}))
	defer server.Close()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	// a logger takes the output there is when it is made
	stdout := os.Stdout
	os.Stdout = w
	named := NewEndpoint[string, JSON](server.URL).Name("Gmail")
	os.Stdout = stdout

	if _, err := named.Get(); err != nil {
		t.Fatal(err)
	}
	w.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	line := regexp.MustCompile("\x1b\\[[0-9;]*m").ReplaceAllString(string(b), "")
	if !strings.Contains(line, "[DBG] [Gmail] GET:") {
		t.Fatalf("logged %q", line)
	}
}
