package bridge

// An agent run by a non-interactive shell (`sh -c '<script>'`, as Team Agent
// seats are) cannot be replaced by typing into that shell: when the agent
// exits, the script goes on to its own epilogue. Pi's process title also
// erases its argv there. The script is then the launch proof: exactly one
// literal command in it runs the agent. A replacement re-runs the same script
// with only that command's arguments changed, so the launcher's environment,
// working directory and exit protocol stay what the launcher made them.
// @contract
// @pre script comes from the verified agent's launching shell or pane start command
// @post one fully literal agent command, its argv and its byte span in the script
// @err a non-literal, ambiguous or absent agent command is not a launch proof
// @inv the script is parsed, never evaluated; argv stays host-private

import (
	"errors"
	"path/filepath"
	"strings"
)

var posixShells = map[string]bool{"sh": true, "bash": true, "zsh": true, "dash": true, "ksh": true}

func shellName(arg0 string) string { return strings.TrimPrefix(filepath.Base(arg0), "-") }

// shellScript returns the index of the command string in `sh [options] -c script [name args...]`.
func shellScript(argv []string) (int, bool) {
	if len(argv) == 0 || !posixShells[shellName(argv[0])] {
		return 0, false
	}
	command := false
	for i := 1; i < len(argv); i++ {
		arg := argv[i]
		switch {
		case arg == "-o" || arg == "+o" || arg == "-O" || arg == "+O":
			i++
		case strings.HasPrefix(arg, "--"):
		case len(arg) > 1 && (arg[0] == '-' || arg[0] == '+'):
			command = command || (arg[0] == '-' && strings.ContainsRune(arg[1:], 'c'))
		default:
			return i, command
		}
	}
	return 0, false
}

// interactiveShell: a shell given neither a command string nor a script file
// reads its commands from the terminal, so a command typed into the pane runs.
func interactiveShell(argv []string) bool {
	if len(argv) == 0 || !(posixShells[shellName(argv[0])] || shellName(argv[0]) == "fish") {
		return false
	}
	for i := 1; i < len(argv); i++ {
		arg := argv[i]
		switch {
		case arg == "-o" || arg == "+o" || arg == "-O" || arg == "+O":
			i++
		case strings.HasPrefix(arg, "--"):
		case len(arg) > 1 && (arg[0] == '-' || arg[0] == '+'):
			if arg[0] == '-' && strings.ContainsRune(arg[1:], 'c') {
				return false
			}
		default:
			return false
		}
	}
	return true
}

type scriptWord struct {
	value      string
	start, end int
}

type scriptCommand struct {
	words   []scriptWord
	literal bool // no expansion, and no argument after a redirection
}

// scriptCommands splits a POSIX shell script into simple commands. Expansions
// make a command non-literal; redirection targets are not arguments. A here-document
// or unterminated quote makes the whole script unreadable (nil).
func scriptCommands(s string) []scriptCommand {
	var out []scriptCommand
	cmd := scriptCommand{literal: true}
	var word strings.Builder
	inWord, wordLiteral, start := false, true, 0
	redirectTarget, redirected := false, false
	endWord := func(end int) {
		if inWord {
			if !wordLiteral {
				cmd.literal = false
			}
			if redirectTarget {
				redirectTarget = false
			} else {
				if redirected {
					cmd.literal = false
				}
				cmd.words = append(cmd.words, scriptWord{value: word.String(), start: start, end: end})
			}
		}
		word.Reset()
		inWord, wordLiteral = false, true
	}
	endCommand := func() {
		if len(cmd.words) > 0 {
			out = append(out, cmd)
		}
		cmd = scriptCommand{literal: true}
		redirectTarget, redirected = false, false
	}
	begin := func(i int) {
		if !inWord {
			inWord, start = true, i
		}
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\\':
			begin(i)
			if i+1 < len(s) {
				i++
				if s[i] != '\n' {
					word.WriteByte(s[i])
				}
			}
		case c == '\'':
			begin(i)
			j := strings.IndexByte(s[i+1:], '\'')
			if j < 0 {
				return nil
			}
			word.WriteString(s[i+1 : i+1+j])
			i += j + 1
		case c == '"':
			begin(i)
			for i++; i < len(s) && s[i] != '"'; i++ {
				switch s[i] {
				case '\\':
					if i+1 < len(s) && strings.IndexByte("$`\"\\\n", s[i+1]) >= 0 {
						i++
						if s[i] != '\n' {
							word.WriteByte(s[i])
						}
						continue
					}
					word.WriteByte('\\')
				case '$', '`':
					wordLiteral = false
					i = skipExpansion(s, i) - 1
				default:
					word.WriteByte(s[i])
				}
			}
			if i >= len(s) {
				return nil
			}
		case c == '$' || c == '`':
			begin(i)
			wordLiteral = false
			i = skipExpansion(s, i) - 1
		case c == ' ' || c == '\t' || c == '\r':
			endWord(i)
		case c == '#' && !inWord:
			if j := strings.IndexByte(s[i:], '\n'); j < 0 {
				i = len(s)
			} else {
				i += j - 1
			}
		case c == '<' || c == '>':
			if inWord && wordLiteral && isDigits(word.String()) {
				word.Reset()
				inWord = false // the file descriptor, not an argument
			}
			endWord(i)
			j := i + 1
			for j < len(s) && strings.IndexByte("<>&|", s[j]) >= 0 {
				j++
			}
			if strings.Contains(s[i:j], "<<") {
				return nil
			}
			i = j - 1
			redirectTarget, redirected = true, true
		case strings.IndexByte(";&|\n()", c) >= 0:
			endWord(i)
			endCommand()
		default:
			begin(i)
			word.WriteByte(c)
		}
	}
	endWord(len(s))
	endCommand()
	return out
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

// skipExpansion returns the index just past the expansion starting at s[i].
func skipExpansion(s string, i int) int {
	if s[i] == '`' {
		for j := i + 1; j < len(s); j++ {
			if s[j] == '\\' {
				j++
			} else if s[j] == '`' {
				return j + 1
			}
		}
		return len(s)
	}
	if i+1 >= len(s) {
		return len(s)
	}
	switch s[i+1] {
	case '(', '{':
		open, close := s[i+1], byte(')')
		if open == '{' {
			close = '}'
		}
		depth := 0
		for j := i + 1; j < len(s); j++ {
			switch s[j] {
			case '\\':
				j++
			case '\'':
				if k := strings.IndexByte(s[j+1:], '\''); k >= 0 {
					j += k + 1
				} else {
					return len(s)
				}
			case open:
				depth++
			case close:
				if depth--; depth == 0 {
					return j + 1
				}
			}
		}
		return len(s)
	}
	j := i + 1
	if strings.IndexByte("?$#@*!-0123456789", s[j]) >= 0 {
		return j + 1
	}
	for j < len(s) && (s[j] == '_' || s[j] >= 'a' && s[j] <= 'z' || s[j] >= 'A' && s[j] <= 'Z' || s[j] >= '0' && s[j] <= '9') {
		j++
	}
	return j
}

var scriptKeywords = map[string]bool{"{": true, "}": true, "!": true, "if": true, "then": true, "else": true, "elif": true, "while": true, "until": true, "do": true, "exec": true}

// scriptAgent finds the one literal command in script that runs provider.
func scriptAgent(script, provider string) (args []string, start, end int, err error) {
	commands := scriptCommands(script)
	if commands == nil {
		return nil, 0, 0, errors.New("agent launch script is not readable")
	}
	found := false
	for _, cmd := range commands {
		words := cmd.words
		for len(words) > 0 && (scriptKeywords[words[0].value] || assignment(words[0].value)) {
			words = words[1:]
		}
		argv := make([]string, len(words))
		for i, w := range words {
			argv[i] = w.value
		}
		if p, _, _, ok := agentArguments(argv); !ok || p != provider {
			continue
		}
		if !cmd.literal || found {
			return nil, 0, 0, errors.New("agent launch script is not a unique literal command")
		}
		found, args, start, end = true, argv, words[0].start, words[len(words)-1].end
	}
	if !found {
		return nil, 0, 0, errors.New("agent launch script runs no literal agent command")
	}
	return args, start, end, nil
}

func assignment(word string) bool {
	name, _, ok := strings.Cut(word, "=")
	if !ok || name == "" || name[0] >= '0' && name[0] <= '9' {
		return false
	}
	for _, r := range name {
		if r != '_' && !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// launchScript is a shell argv whose script runs the agent at [start,end).
type launchScript struct {
	argv       []string
	index      int
	args       []string // the agent command as the script writes it
	start, end int
}

// programWords counts the words naming the program: an interpreter runs its script.
func programWords(args []string) int {
	if base := filepath.Base(args[0]); (base == "node" || base == "bun") && len(args) > 1 {
		return 2
	}
	return 1
}

func findLaunchScript(argv []string, provider string) (launchScript, error) {
	index, ok := shellScript(argv)
	if !ok {
		return launchScript{}, errors.New("agent launcher is not a shell script")
	}
	args, start, end, err := scriptAgent(argv[index], provider)
	if err != nil {
		return launchScript{}, err
	}
	return launchScript{argv: argv, index: index, args: args, start: start, end: end}, nil
}

// with returns the launcher argv running args in place of the agent command.
// The script's own program word stays: it may be a launcher that sets up the
// agent's environment before running the binary the kernel reports.
func (l launchScript) with(args []string) []string {
	var quoted []string
	for _, arg := range l.args[:programWords(l.args)] {
		quoted = append(quoted, shellQuote(arg))
	}
	for _, arg := range args[programWords(args):] {
		quoted = append(quoted, shellQuote(arg))
	}
	script := l.argv[l.index]
	argv := append([]string(nil), l.argv...)
	argv[0] = strings.TrimPrefix(argv[0], "-")
	argv[l.index] = script[:l.start] + strings.Join(quoted, " ") + script[l.end:]
	return argv
}

type launcher int

const (
	launchedOther  launcher = iota // no shell between the agent and the pane root
	launchedTyped                  // typed into a shell reading the terminal
	launchedScript                 // a command of a shell script (`sh -c`)
)

// agentLauncher classifies how pid was started by its nearest shell ancestor up to
// the pane root; for the root itself, by the pane start command. A script that
// does not run the agent as one literal command is an error, never a guess.
func agentLauncher(pid, root int, startCommand, provider string) (launcher, launchScript, error) {
	if pid == root {
		argv, err := startArguments(startCommand)
		if _, ok := shellScript(argv); err != nil || !ok {
			return launchedOther, launchScript{}, nil
		}
		l, err := findLaunchScript(argv, provider)
		return launchedScript, l, err
	}
	for at, steps := pid, 0; at != root && steps < 32; steps++ {
		parent, err := parentPID(at)
		if err != nil {
			return launchedOther, launchScript{}, err
		}
		argv, err := processArguments(parent)
		if err != nil {
			return launchedOther, launchScript{}, err
		}
		if _, _, _, agent := agentArguments(argv); agent {
			break // started by another agent, not by a launcher
		}
		if interactiveShell(argv) {
			return launchedTyped, launchScript{}, nil
		}
		if _, ok := shellScript(argv); ok {
			l, err := findLaunchScript(argv, provider)
			return launchedScript, l, err
		}
		if parent <= 1 {
			break
		}
		at = parent
	}
	return launchedOther, launchScript{}, nil
}
