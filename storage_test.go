package ion_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/sokool/ion"
)

func TestGet_concurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			key := fmt.Sprintf("%s:%d", t.Name(), i)
			ion.Set(context.Background(), key, i)
			var got int
			if ion.Get(context.Background(), key, &got); got != i {
				t.Errorf("Get(%q) = %d, want %d", key, got, i)
			}
		})
	}
	wg.Wait()
}
