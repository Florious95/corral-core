package bridge

import (
	"reflect"
	"testing"
)

func TestNativeStartArgumentsAreLiteralAndExact(t *testing.T) {
	for _, tc := range []struct {
		command, mode, session string
		ok                     bool
	}{
		{`pi --mode rpc --session "a b.jsonl"`, "rpc", "a b.jsonl", true},
		{`exec /opt/bin/pi --session 'a b.jsonl'`, "tui", "a b.jsonl", true},
		{`"'pi' '--mode' 'rpc' '--session' 'a b.jsonl'"`, "rpc", "a b.jsonl", true},
		{`node /opt/pi-coding-agent/dist/cli.js --mode=rpc --session=id`, "rpc", "id", true},
		{`pi --session-id id`, "tui", "id", true},
		{`bash -c 'pi --mode rpc'`, "", "", false},
		{`pi --mode rpc; other`, "", "", false},
		{"pi --session $(secret)", "", "", false},
		{`pi --session "$SECRET"`, "", "", false},
		{`zsh`, "", "", false},
		{`pi --mode print`, "", "", false},
	} {
		args, err := nativeStartArguments(tc.command)
		if (err == nil) != tc.ok {
			t.Fatalf("literal parser availability mismatch for %q", tc.command)
		}
		if tc.ok {
			mode, session, ok := piArguments(args)
			if !ok || mode != tc.mode || session != tc.session {
				t.Fatal("mode/session mismatch")
			}
		}
	}
}

func TestPiCommandPreservesNativeOptions(t *testing.T) {
	process := PiProcess{Args: []string{"pi", "--provider", "p", "--model", "m", "--name", "a b", "--mode", "rpc", "--session", "old", "--session-dir", "/sessions"}}
	want := []string{"pi", "--session", "/exact session.jsonl", "--provider", "p", "--model", "m", "--name", "a b", "--session-dir", "/sessions"}
	if got, err := PiCommand(process, "tui", "--session", "/exact session.jsonl"); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("native TUI command=%q err=%v", got, err)
	}
	want = []string{"pi", "--mode", "rpc", "--session-id", "new-id", "--provider", "p", "--model", "m", "--name", "a b", "--session-dir", "/sessions"}
	if got, err := PiCommand(process, "rpc", "--session-id", "new-id"); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("native RPC command=%q err=%v", got, err)
	}
}

// The launch is carried over as written, options this daemon does not know
// included (an extension's flag and its value, a trailing value option). Only
// the mode, the session selection and the prompts the launch fed change.
func TestPiCommandKeepsTheLaunchUntouched(t *testing.T) {
	launch := []string{"pi", "--plan-mode", "strict", "--model", "m", "--tui-mode", "fullscreen", "--yolo", "--no-skills",
		"--extension-flag=on", "--use-theme", "dark", "--thinking"}
	kept := launch[1:]
	rpc, err := PiCommand(PiProcess{Args: launch}, "rpc", "--session", "/s.jsonl")
	if want := append([]string{"pi", "--mode", "rpc", "--session", "/s.jsonl"}, kept...); err != nil || !reflect.DeepEqual(rpc, want) {
		t.Fatalf("rpc command=%q err=%v", rpc, err)
	}
	// The way back keeps it too, and converting again changes nothing.
	tui, err := PiCommand(PiProcess{Args: rpc}, "tui", "--session", "/s.jsonl")
	if want := append([]string{"pi", "--session", "/s.jsonl"}, kept...); err != nil || !reflect.DeepEqual(tui, want) {
		t.Fatalf("tui command=%q err=%v", tui, err)
	}
	if again, err := PiCommand(PiProcess{Args: tui}, "rpc", "--session", "/s.jsonl"); err != nil || !reflect.DeepEqual(again, rpc) {
		t.Fatalf("second round=%q err=%v", again, err)
	}
}

// A terminal launch's first prompt and @file are consumed by that launch: RPC
// rejects @file and the way back would replay the prompt, so neither survives.
// An unknown option's value is told from a prompt the way Pi tells it.
func TestPiCommandDropsPromptsAndSessionSelection(t *testing.T) {
	process := PiProcess{Args: []string{"pi", "-c", "--model", "m", "--plan", "do it", "--flag", "@notes.md", "fix it", "--fork", "f", "--no-skills", "--", "-literal prompt"}}
	got, err := PiCommand(process, "rpc", "--session", "/s.jsonl")
	if want := []string{"pi", "--mode", "rpc", "--session", "/s.jsonl", "--model", "m", "--plan", "do it", "--flag", "--no-skills"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("rpc command=%q err=%v", got, err)
	}
	got, err = PiCommand(PiProcess{Args: []string{"pi"}}, "rpc")
	if want := []string{"pi", "--mode", "rpc"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("fresh rpc command=%q err=%v", got, err)
	}
	node := PiProcess{Args: []string{"/usr/bin/node", "/opt/x/pi-coding-agent/dist/cli.js", "--name", "a", "hello"}}
	got, err = PiCommand(node, "rpc")
	if want := []string{"/usr/bin/node", "/opt/x/pi-coding-agent/dist/cli.js", "--mode", "rpc", "--name", "a"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("node rpc command=%q err=%v", got, err)
	}
}

func TestPiLaunchRefusesOnlyWhatHoldsNoPane(t *testing.T) {
	for _, args := range [][]string{
		{"pi", "--print", "x"}, // one-shot, never a held pane
		{"pi", "--export", "x"},
		{"zsh"},
	} {
		if _, err := PiCommand(PiProcess{Args: args}, "rpc"); err == nil {
			t.Fatalf("%q must fail closed", args)
		}
	}
	l, err := ParsePiLaunch([]string{"pi", "--session-id=abc", "-r", "--no-session", "--unknown-bool", "--fork", "f"})
	if err != nil || l.SessionID != "abc" || !l.Resume || !l.NoSession || l.Fork != "f" || !reflect.DeepEqual(l.Options, []string{"--unknown-bool"}) {
		t.Fatalf("launch=%+v err=%v", l, err)
	}
}
