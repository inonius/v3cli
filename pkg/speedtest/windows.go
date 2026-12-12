package speedtest

// Byte-count windows of the download and upload tests.
//
// LibreSpeed reports one average per direction. To see how the rate moved
// during a test, the bytes through http.DefaultClient are counted while a
// direction is being recorded, summed over all streams (the download as the
// response bodies are read, the upload as the request bodies are handed to
// the socket), and the elapsed time is noted each time the total passes a
// multiple of the window size. Each upload POST is recorded too (connection,
// start, response, bytes), the exact per-stream measure of the upload. The raw times are reported; rates, warm-up
// cuts and statistics are left to the analysis.

import (
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	clientTypes "github.com/inonius/v3cli/api/client"
)

const (
	dirNone int32 = iota
	dirDownload
	dirUpload
)

type windowRecorder struct {
	window int64

	mu      sync.Mutex
	dir     atomic.Int32
	session atomic.Int64
	start   time.Time
	total   atomic.Int64
	next    atomic.Int64
	times   []int64
	// upload POSTs: conn, start_us, end_us, bytes, status (see Window.Posts)
	posts [][5]int64
	// connections by identity: a new connection that reuses a closed one's
	// local port is another connection
	conns map[net.Conn]int64
}

var recorder = &windowRecorder{}

// SetWindowBytes sets the window size; 0 turns recording off.
func SetWindowBytes(n int64) { recorder.window = n }

func (r *windowRecorder) begin(dir int32) {
	if r.window <= 0 {
		return
	}
	r.mu.Lock()
	r.session.Add(1)
	r.start = time.Now()
	r.total.Store(0)
	r.next.Store(r.window)
	r.times = r.times[:0]
	r.posts = nil
	r.conns = map[net.Conn]int64{}
	r.dir.Store(dir)
	r.mu.Unlock()
}

func (r *windowRecorder) end() *clientTypes.Window {
	if r.window <= 0 {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.dir.Store(dirNone)
	r.session.Add(1)
	t := append([]int64(nil), r.times...)
	// streams append concurrently; a boundary crossed by two reads at once
	// can be noted out of order
	sort.Slice(t, func(i, j int) bool { return t[i] < t[j] })
	p := append([][5]int64(nil), r.posts...)
	sort.Slice(p, func(i, j int) bool { return p[i][1] < p[j][1] })
	return &clientTypes.Window{
		StartUnixUs: r.start.UnixMicro(),
		DurationUs:  time.Since(r.start).Microseconds(),
		TotalBytes:  r.total.Load(),
		TimesUs:     t,
		Posts:       p,
	}
}

// addPost notes one upload POST of this session: its connection (numbered
// in order of first use), when it got the connection, when its response
// arrived (or it failed), its body bytes and the HTTP status (0: none).
func (r *windowRecorder) addPost(session int64, conn net.Conn, start, end time.Time, bytes int64, status int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.session.Load() != session {
		return
	}
	id, ok := r.conns[conn]
	if !ok {
		id = int64(len(r.conns))
		r.conns[conn] = id
	}
	r.posts = append(r.posts, [5]int64{id, start.Sub(r.start).Microseconds(),
		end.Sub(r.start).Microseconds(), bytes, int64(status)})
}

func (r *windowRecorder) add(session int64, n int) {
	if n <= 0 || r.session.Load() != session {
		return
	}
	total := r.total.Add(int64(n))
	for {
		nb := r.next.Load()
		if total < nb {
			return
		}
		if r.next.CompareAndSwap(nb, nb+r.window) {
			r.mu.Lock()
			if r.session.Load() == session {
				r.times = append(r.times, time.Since(r.start).Microseconds())
			}
			r.mu.Unlock()
		}
	}
}

type countingBody struct {
	io.ReadCloser
	session int64
}

func (b *countingBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	recorder.add(b.session, n)
	return n, err
}

// uploadBody counts one upload request body as it is handed to the socket:
// into the windows (all streams) and for the POST record.
type uploadBody struct {
	io.ReadCloser
	session int64
	n       atomic.Int64
}

func (b *uploadBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	recorder.add(b.session, n)
	b.n.Add(int64(n))
	return n, err
}

// recordingTransport counts the download as the response bodies are read
// (bytes received). The upload windows count the request bodies as they are
// handed to the socket, which runs ahead of the network by the send buffer
// and the data in flight (on Linux about 20 ms per stream at 1 Gbit/s). The
// exact upload record is per POST: LibreSpeed sends 1 MiB POSTs back to back
// on each stream, and the server answers after it has read the whole body,
// so a POST from its start to its response is that stream's rate over that
// time. POSTs cut off at the end of the test return after the recording
// ended and are not recorded; status 0 = a POST that failed during it.
type recordingTransport struct{ base http.RoundTripper }

func (t recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	dir, session := recorder.dir.Load(), recorder.session.Load()
	if dir == dirUpload && req.Body != nil {
		// The POST starts when it has its connection: before that it may
		// wait for one (LibreSpeed starts the next POST before the previous
		// response is closed) or dial a new one.
		var conn net.Conn
		var start time.Time
		req = req.Clone(httptrace.WithClientTrace(req.Context(), &httptrace.ClientTrace{
			GotConn: func(i httptrace.GotConnInfo) { conn = i.Conn; start = time.Now() },
		}))
		ub := &uploadBody{ReadCloser: req.Body, session: session}
		req.Body = ub
		called := time.Now()
		resp, err := t.base.RoundTrip(req)
		if start.IsZero() {
			start = called
		}
		status := 0
		if err == nil {
			status = resp.StatusCode
		}
		recorder.addPost(session, conn, start, time.Now(), ub.n.Load(), status)
		return resp, err
	}
	resp, err := t.base.RoundTrip(req)
	if err == nil && dir == dirDownload && resp.Body != nil {
		resp.Body = &countingBody{resp.Body, session}
	}
	return resp, err
}

func newRecordingTransport(base http.RoundTripper) http.RoundTripper {
	if recorder.window <= 0 {
		return base
	}
	return recordingTransport{base}
}
