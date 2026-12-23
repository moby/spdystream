package spdy

// FramerOption allows callers to customize a Framer.
type FramerOption func(*Framer)

// WithMaxControlFramePayloadSize sets the control-frame payload limit.
func WithMaxControlFramePayloadSize(size uint32) FramerOption {
	return func(f *Framer) {
		f.maxFrameLength = size
	}
}

// WithMaxHeaderFieldSize sets the per-header name/value size limit.
func WithMaxHeaderFieldSize(size uint32) FramerOption {
	return func(f *Framer) {
		f.maxHeaderFieldSize = size
	}
}

// WithMaxHeaderCount sets the maximum number of headers in a frame.
func WithMaxHeaderCount(count uint32) FramerOption {
	return func(f *Framer) {
		f.maxHeaderCount = count
	}
}

// WithHeaderCompressionLevel sets the zlib level for the headers that the Framer
// writes. The default is zlib.BestCompression. Peers can read any level.
//
// The compressor is allocated when the first headers are written and kept for
// the life of the Framer. Its size depends on the level and on the Go version:
// with Go 1.27 it is about 1.1 MiB by default and 0.3 MiB with zlib.HuffmanOnly.
//
// NewFramerWithOptions returns an error if zlib does not support the level.
func WithHeaderCompressionLevel(level int) FramerOption {
	return func(f *Framer) {
		f.headerCompressionLevel = level
	}
}
