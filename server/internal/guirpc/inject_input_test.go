package guirpc

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"
)

// The HTTP injection maps these verdicts to 409 and 503; they must stay distinguishable.
func TestInjectedPromptVerdictsAreTyped(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	prompt := []byte(`{"type":"prompt","id":"inj-1","message":"hi"}`)
	if err := newWorker(nil).sendInputContext(ctx, prompt, true, "", nil); !errors.Is(err, errNoAgent) {
		t.Fatalf("unattached input = %v", err)
	}
	var stdin bytes.Buffer
	w := newWorker(&stdin)
	w.setSwitching(true)
	if err := w.sendInputContext(ctx, prompt, true, "", nil); !errors.Is(err, ErrSwitching) || stdin.Len() != 0 {
		t.Fatalf("switching input = %v, written %d", err, stdin.Len())
	}
	w.setSwitching(false)
	if err := w.sendInputContext(ctx, prompt, true, "", nil); err != nil || stdin.String() != string(prompt)+"\n" {
		t.Fatalf("attached input = %v %q", err, stdin.String())
	}
}
