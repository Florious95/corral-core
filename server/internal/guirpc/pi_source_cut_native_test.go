package guirpc

// Opt-in real installed Pi test. Creates only a disposable private RPC process and public extension;
// no provider, credentials, model request, user session, tmux server or global installation is modified.
import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestPiSourceCutRealPrivateRPC(t *testing.T) {
	root := os.Getenv("ISSUE85_NATIVE_CUT_ROOT")
	if root == "" {
		t.Skip("requires an explicitly owned private project root")
	}
	root, err := filepath.Abs(root)
	if err != nil || !strings.Contains(root, "/.team/nodes/issue85-dev/") {
		t.Fatal("native probe root must be inside owned project node")
	}
	dir, err := os.MkdirTemp(root, "native-cut-")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"agent", "tmp"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	extension := filepath.Join(dir, "stimulus.ts")
	if err := os.WriteFile(extension, []byte(`export default function(pi) {
 pi.registerCommand("issue85-cut-async", {handler:async(args)=> { await Promise.resolve(); pi.sendMessage({customType:"cut-fixture",content:args,display:true},{triggerTurn:false}); }});
 pi.registerCommand("issue85-cut-sync", {handler:async(args)=> { pi.sendMessage({customType:"cut-fixture",content:args,display:true},{triggerTurn:false}); }});
 pi.registerCommand("issue85-cut-exit", {handler:async(_args,ctx)=> { ctx.shutdown(); }});
}`), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "pi", "--mode", "rpc", "--no-session", "--offline", "--no-extensions", "-e", extension, "--no-skills", "--no-context-files", "--no-prompt-templates")
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME"), "LANG=en_US.UTF-8", "DO_NOT_TRACK=1", "PI_CODING_AGENT_DIR=" + filepath.Join(dir, "agent"), "TMPDIR=" + filepath.Join(dir, "tmp")}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := os.Create(filepath.Join(dir, "stderr"))
	if err != nil {
		t.Fatal(err)
	}
	defer stderr.Close()
	cmd.Stderr = stderr
	output, err := os.Create(filepath.Join(dir, "stdout.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	var writeMu sync.Mutex
	var writes []string
	markerWritten := make(chan struct{}, 1)
	w := newWorker(contextInputFunc(func(ctx context.Context, raw []byte) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		var command struct {
			Type string `json:"type"`
		}
		_ = json.Unmarshal(raw, &command)
		writeMu.Lock()
		writes = append(writes, command.Type)
		writeMu.Unlock()
		_, err := stdin.Write(raw)
		if command.Type == "get_state" {
			select {
			case markerWritten <- struct{}{}:
			default:
			}
		}
		return err
	}))
	s := &session{ctx: ctx, cancel: cancel, w: w}
	readDone := make(chan struct{})
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waited := false
	defer func() {
		cancel()
		_ = stdin.Close()
		if !waited {
			_ = cmd.Wait()
		}
		<-readDone
		w.shutdown()
	}()
	go func() {
		defer close(readDone)
		scan := bufio.NewScanner(stdout)
		scan.Buffer(make([]byte, 64<<10), MaxRecord)
		for scan.Scan() {
			raw := append([]byte(nil), scan.Bytes()...)
			_, _ = output.Write(append(append([]byte(nil), raw...), '\n'))
			s.ingest(raw)
		}
	}()
	// A startup marker makes readiness explicit, but is not reused for the actual fenced captures.
	if _, err := w.requestContext(ctx, map[string]any{"type": "get_state"}, switchReplyTimeout); err != nil {
		t.Fatal(err)
	}
	select {
	case <-markerWritten:
	default:
	}
	for round := 0; round < 6; round++ {
		before, after := fmt.Sprintf("PREDECESSOR_%d", round), fmt.Sprintf("SUCCESSOR_%d", round)
		prompt, _ := json.Marshal(map[string]any{"type": "prompt", "id": fmt.Sprintf("p%d", round), "message": "/issue85-cut-async " + before})
		if err := w.sendUser(prompt); err != nil {
			t.Fatal(err)
		}
		done := make(chan cutResult, 1)
		go func() {
			cut, err := w.capturePiCut(ctx, "private-real-pi-source", "", func(ordinal uint64) (any, error) { return ordinal, nil })
			done <- cutResult{cut, err}
		}()
		select {
		case <-markerWritten:
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		successorDone := make(chan error, 1)
		go func() {
			raw, _ := json.Marshal(map[string]any{"type": "prompt", "id": fmt.Sprintf("s%d", round), "message": "/issue85-cut-sync " + after})
			successorDone <- w.sendUser(raw)
		}()
		result := <-done
		if result.err != nil {
			t.Fatal(result.err)
		}
		var snapshot struct {
			Entries []piSessionEntry `json:"entries"`
		}
		if err := json.Unmarshal(result.cut.data, &snapshot); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, entry := range snapshot.Entries {
			var text string
			_ = json.Unmarshal(entry.Content, &text)
			if text == before && entry.ID != "" {
				found = true
			}
			if text == after {
				t.Fatalf("successor crossed F, round=%d ordinal=%d", round, result.cut.ordinal)
			}
		}
		if !found {
			t.Fatalf("predecessor completion missing from native prefix, round=%d F=%d", round, result.cut.ordinal)
		}
		if err := <-successorDone; err != nil {
			t.Fatal(err)
		}
		t.Logf("round=%d native_F=%d state=%v entries=%d predecessor_present=true successor_absent=true", round, result.cut.ordinal, result.cut.state, len(snapshot.Entries))
	}
	if err := w.sendUser([]byte(`{"type":"prompt","message":"/issue85-cut-exit"}`)); err != nil {
		t.Fatal(err)
	}
	<-readDone
	if err := cmd.Wait(); err != nil {
		waited = true
		t.Fatal(err)
	}
	waited = true
	writeMu.Lock()
	raw, _ := json.Marshal(writes)
	writeMu.Unlock()
	if err := os.WriteFile(filepath.Join(dir, "write-order.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	t.Logf("private native exit=0, artifacts=%s; source fence only, not Manager/windowed/Android acceptance", dir)
}
