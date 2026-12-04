//go:build windows

package pet

// Config defines the appearance and movement style of one executable.
type Config struct {
	Title, WindowClass, MutexName    string
	SmallSize, MediumSize, LargeSize int
	Human, RoamByDefault             bool
	FeetOffset                       float64
}

// FrameSource reads an embedded or locally installed frame using its path.
type FrameSource func(name string) ([]byte, error)
