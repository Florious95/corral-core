package bridge

import "testing"

func TestCommandMetadataArgumentsDoNotRequireNativeLaunchAuthority(t *testing.T) {
	for _, tc := range []struct {
		name, provider, mode string
		args                 []string
		known                bool
	}{
		{"erased_tui", "pi", "tui", []string{"pi"}, true},
		{"erased_tui_empty_tail", "pi", "tui", []string{"pi", "", ""}, true},
		{"erased_rpc", "pi", "rpc", []string{"pi-rpc"}, true},
		{"erased_rpc_empty_tail", "pi", "rpc", []string{"pi-rpc", ""}, true},
		{"literal_rpc", "pi", "rpc", []string{"pi", "--mode", "rpc"}, true},
		{"rpc_title_with_arguments", "", "", []string{"pi-rpc", "not-erased"}, false},
		{"print_not_interactive", "", "", []string{"pi", "--mode", "print"}, false},
		{"pane_title_not_identity", "", "", []string{"pi leader"}, false},
		{"shell_not_provider", "", "", []string{"sh", "-c", "pi"}, false},
		{"no_arguments", "", "", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			provider, mode, known := commandAgentArguments(tc.args)
			if provider != tc.provider || mode != tc.mode || known != tc.known {
				t.Fatalf("classification = %q/%q/%v, want %q/%q/%v", provider, mode, known, tc.provider, tc.mode, tc.known)
			}
		})
	}
	if _, err := nativeStartArguments("sh -c 'pi'"); err == nil {
		t.Fatal("read-only metadata must not loosen native shell-launch authority")
	}
	if _, err := nativeStartArguments("env EXAMPLE=fixture pi"); err == nil {
		t.Fatal("read-only metadata must not loosen native environment-launch authority")
	}
}
