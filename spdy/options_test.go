package spdy

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io/ioutil"
	"net"
	"reflect"
	"testing"
)

func TestNewFramerWithOptions(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	defer func() {
		_ = clientConn.Close()
		_ = serverConn.Close()
	}()

	framer, err := NewFramerWithOptions(clientConn, clientConn,
		WithMaxControlFramePayloadSize(1024),
		WithMaxHeaderFieldSize(128),
		WithMaxHeaderCount(16),
	)
	if err != nil {
		t.Fatalf("Error creating spdy connection with options: %s", err)
	}

	if got := framer.maxFrameLength; got != 1024 {
		t.Fatalf("Unexpected MaxControlFramePayloadSize: %d", got)
	}
	if got := framer.maxHeaderFieldSize; got != 128 {
		t.Fatalf("Unexpected MaxHeaderFieldSize: %d", got)
	}
	if got := framer.maxHeaderCount; got != 16 {
		t.Fatalf("Unexpected MaxHeaderCount: %d", got)
	}
}

func TestWithHeaderCompressionLevel(t *testing.T) {
	for level := zlib.HuffmanOnly; level <= zlib.BestCompression; level++ {
		level := level
		t.Run(fmt.Sprintf("level %d", level), func(t *testing.T) {
			// The peer uses the defaults and reads and writes the same frames.
			toPeer, fromPeer := new(bytes.Buffer), new(bytes.Buffer)
			framer, err := NewFramerWithOptions(toPeer, fromPeer, WithHeaderCompressionLevel(level))
			if err != nil {
				t.Fatal("NewFramerWithOptions:", err)
			}
			peer, err := NewFramer(fromPeer, toPeer)
			if err != nil {
				t.Fatal("NewFramer:", err)
			}

			// Each direction is a single zlib stream, so send several frames.
			for i := 0; i < 3; i++ {
				for _, frame := range []Frame{
					&SynStreamFrame{StreamId: 1, Headers: HeadersFixture},
					&SynReplyFrame{StreamId: 1, Headers: HeadersFixture},
					&HeadersFrame{StreamId: 1, Headers: HeadersFixture},
				} {
					checkRoundTrip(t, framer, peer, frame)
					checkRoundTrip(t, peer, framer, frame)
				}
			}
		})
	}
}

func checkRoundTrip(t *testing.T, w, r *Framer, frame Frame) {
	t.Helper()
	if err := w.WriteFrame(frame); err != nil {
		t.Fatal("WriteFrame:", err)
	}
	got, err := r.ReadFrame()
	if err != nil {
		t.Fatal("ReadFrame:", err)
	}
	if !reflect.DeepEqual(got, frame) {
		t.Fatalf("got: %#v\nwant: %#v", got, frame)
	}
}

func TestWithHeaderCompressionLevelInvalid(t *testing.T) {
	if _, err := NewFramerWithOptions(ioutil.Discard, nil, WithHeaderCompressionLevel(10)); err == nil {
		t.Fatal("expected an error for an invalid compression level")
	}
}

// BenchmarkHeaderCompressionLevel reports, as B/op, the memory that a new
// Framer allocates to write its first headers.
func BenchmarkHeaderCompressionLevel(b *testing.B) {
	for _, level := range []int{zlib.HuffmanOnly, zlib.NoCompression, zlib.BestSpeed, zlib.BestCompression} {
		b.Run(fmt.Sprintf("level %d", level), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				framer, err := NewFramerWithOptions(ioutil.Discard, nil, WithHeaderCompressionLevel(level))
				if err != nil {
					b.Fatal("NewFramerWithOptions:", err)
				}
				if err := framer.WriteFrame(&SynStreamFrame{StreamId: 1, Headers: HeadersFixture}); err != nil {
					b.Fatal("WriteFrame:", err)
				}
			}
		})
	}
}
