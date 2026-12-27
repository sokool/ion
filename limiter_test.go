package ion_test

import (
	"context"
	"sync"
	"testing"

	"github.com/sokool/ion"
)

func TestNewLimiter(t *testing.T) {
	l := ion.NewLimiter(1000)
	var wg sync.WaitGroup
	for _, key := range []string{"a", "b", "a", "b"} {
		wg.Go(func() {
			if err := l.Check(context.Background(), key); err != nil {
				t.Errorf("Check(%q) error = %v", key, err)
			}
		})
	}
	wg.Wait()
}
