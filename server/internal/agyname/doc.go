// Package agyname passively binds Antigravity's manual rename overlay to a tmux
// pane by its foreground process and held presence lock. It never spawns a
// process, reads log bodies, polls on a timer, or guesses a title from cwd.
// Uncertain identity, ownership, syntax or watch registration means no override.
// Only the API's exact provider=="antigravity" projection may consume a title.
// One kqueue actor owns mutable state; readers see immutable publications.
package agyname
