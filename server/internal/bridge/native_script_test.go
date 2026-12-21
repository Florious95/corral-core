package bridge

import (
	"reflect"
	"strings"
	"testing"
)

// The shape Team Agent runs a seat in: status marker, the agent, then an epilogue
// that parks the pane when the agent exits.
const teamAgentSeat = `{ tmux -S "${TMUX%%,*}" set-option -p -t "$TMUX_PANE" @team-agent-provider-exit-status running >/dev/null 2>&1 || :; } && ` +
	`pi --model 'xai/grok-4.7' --thinking xhigh --extension '/opt/ta/ext.js' --append-system-prompt 'You are grok_dev; it'"'"'s "fine"' --session-dir /w/.team/sessions --session-id 12b2bee4; ` +
	`rc=$?; tmux -S "${TMUX%%,*}" set-option -p -t "$TMUX_PANE" @team-agent-provider-exit-status "$rc" >/dev/null 2>&1; ` +
	`printf "[team-agent worker] %s exited with %s\n" pi "$rc"; trap '' INT QUIT; stty -echo 2>/dev/null; while :; do sleep 3600 & wait "$!"; done`

func TestLaunchScriptFindsTheSeatAgentAndKeepsTheRest(t *testing.T) {
	argv := []string{"/bin/sh", "-lc", teamAgentSeat}
	l, err := findLaunchScript(argv, "pi")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"pi", "--model", "xai/grok-4.7", "--thinking", "xhigh", "--extension", "/opt/ta/ext.js",
		"--append-system-prompt", `You are grok_dev; it's "fine"`, "--session-dir", "/w/.team/sessions", "--session-id", "12b2bee4"}
	if !reflect.DeepEqual(l.args, want) {
		t.Fatalf("seat agent = %q", l.args)
	}
	process := NativeProcess{Args: l.args}
	rpc, err := PiCommand(process, "rpc", "--session", "/w/.team/sessions/s.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	next := l.with(rpc)
	if next[0] != "/bin/sh" || next[1] != "-lc" || len(next) != 3 {
		t.Fatalf("launcher argv = %q", next[:2])
	}
	// Only the agent command changed: marker and epilogue are byte-identical.
	head, tail := teamAgentSeat[:l.start], teamAgentSeat[l.end:]
	if !strings.HasPrefix(next[2], head) || !strings.HasSuffix(next[2], tail) {
		t.Fatal("re-run script changed outside the agent command")
	}
	again, err := findLaunchScript(next, "pi")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(again.args, rpc) {
		t.Fatalf("re-run script runs %q, want %q", again.args, rpc)
	}
	if mode, _, _ := piArguments(again.args); mode != "rpc" {
		t.Fatalf("re-run mode = %q", mode)
	}
}

func TestLaunchScriptKeepsTheLauncherProgram(t *testing.T) {
	// A visible Pi argv names node and its script; the seat script names pi.
	pi, err := findLaunchScript([]string{"sh", "-c", "pi --model x; rc=$?"}, "pi")
	if err != nil {
		t.Fatal(err)
	}
	if got := pi.with([]string{"/opt/node", "/opt/pi-coding-agent/dist/cli.js", "--model", "x", "--mode", "rpc"})[2]; got != "'pi' '--model' 'x' '--mode' 'rpc'; rc=$?" {
		t.Fatalf("node-launched Pi spliced as %q", got)
	}
}

func TestLaunchScriptRefusesWhatItCannotProve(t *testing.T) {
	for _, script := range []string{
		`pi --model "$MODEL"`,            // expansion
		`pi --version; pi --model x`,     // ambiguous
		"cat <<EOF\npi --model x\nEOF",   // here-document
		`echo 'pi'`,                      // not run
		`# pi --model x` + "\n" + `true`, // comment
		`pi --model 'unterminated`,
		`pi >log --model x`, // argument after a redirection
	} {
		if args, _, _, err := scriptAgent(script, "pi"); err == nil {
			t.Fatalf("%q proved %q", script, args)
		}
	}
	for _, script := range []string{`pi --model x 2>&1 | tee log`, `cd /w && PI_X=1 exec pi --model x >/dev/null`, "if true; then\n  pi --model x\nfi"} {
		if args, _, _, err := scriptAgent(script, "pi"); err != nil || !reflect.DeepEqual(args, []string{"pi", "--model", "x"}) {
			t.Fatalf("%q = %q %v", script, args, err)
		}
	}
}

func TestShellLaunchClassification(t *testing.T) {
	for _, tc := range []struct {
		argv                []string
		script, interactive bool
	}{
		{[]string{"-zsh"}, false, true},
		{[]string{"/bin/sh"}, false, true},
		{[]string{"bash", "--login", "-i"}, false, true},
		{[]string{"bash", "-o", "vi"}, false, true},
		{[]string{"sh", "-lc", "pi"}, true, false},
		{[]string{"/bin/bash", "-e", "-c", "pi", "name"}, true, false},
		{[]string{"bash", "/usr/local/bin/grok", "--model", "x"}, false, false},
		{[]string{"team-agent", "pi"}, false, false},
	} {
		_, script := shellScript(tc.argv)
		if script != tc.script || interactiveShell(tc.argv) != tc.interactive {
			t.Fatalf("%q: script=%v interactive=%v", tc.argv, script, interactiveShell(tc.argv))
		}
	}
}
