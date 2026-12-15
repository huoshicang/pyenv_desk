//go:build !darwin

package selfupdate

import "context"

// ExtractApp is not implemented on this platform.
func ExtractApp(_ context.Context, _, _ string, _ func(string)) (string, error) {
	return "", ErrUnsupported
}

// LaunchReplacer is not implemented on this platform.
func LaunchReplacer(_, _ string, _ int) error {
	return ErrUnsupported
}
