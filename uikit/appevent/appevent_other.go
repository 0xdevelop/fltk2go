//go:build !darwin

package appevent

func installReopen(enabled bool) { _ = enabled }

func installQuit(enabled bool) { _ = enabled }
