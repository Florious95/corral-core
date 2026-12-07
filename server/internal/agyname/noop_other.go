//go:build !darwin

package agyname

import "log/slog"

func newPlatformService(*slog.Logger, func()) *Service { return &Service{} }
