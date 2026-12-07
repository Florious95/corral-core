// Package agyname passively binds Antigravity's manual rename overlay to a tmux
// pane by its foreground process and held presence lock. It never spawns a
// process, reads log bodies, polls on a timer, or guesses a title from cwd.
// Uncertain identity, ownership, syntax or watch registration means no override.
// For provider=="antigravity", catalog scans also read native activity in a
// bounded, read-only indexed batch per bound root. This adds no process, timer,
// screen capture or kqueue event; the existing actor publishes only identities
// and titles. Unsupported or untrusted observations remain unknown.
package agyname
