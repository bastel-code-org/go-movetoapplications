//go:build !darwin

package movetoapplications

// Check meldet außerhalb von macOS nie einen Umzug.
func Check() (Info, error) { return Info{}, nil }

// Move ist nur unter macOS verfügbar.
func Move(opts ...Options) error { return ErrUnsupported }

// Suppressed ist außerhalb von macOS immer false.
func Suppressed() bool { return false }

// SetSuppressed ist außerhalb von macOS ohne Wirkung.
func SetSuppressed(on bool) error { return nil }

// AskAndMove ist außerhalb von macOS ohne Wirkung.
func AskAndMove(lang string, quit func()) (bool, error) { return false, nil }

func systemLang() string { return "en" }
