package wt_test

import (
	"crypto/tls"
	"testing"

	"github.com/stretchr/testify/require"
	"go.k6.io/k6/v2/js/modulestest"
	"go.k6.io/k6/v2/lib"
	"go.k6.io/k6/v2/metrics"

	wt "github.com/kelseyqa/xk6-webtransport"
	"github.com/kelseyqa/xk6-webtransport/internal/testbe"
)

// env is a test backend plus a k6 runtime. The module is loaded during init,
// and newEnv then attaches a VU state. JS tests use the global wt; Go tests
// call conn directly. Both share the same samples channel.
type env struct {
	t       *testing.T
	rt      *modulestest.Runtime
	srv     *testbe.Server
	conn    *wt.Connection
	samples chan metrics.SampleContainer
}

type option func(*lib.State)

func withoutTrust() option {
	return func(s *lib.State) { s.TLSConfig = nil }
}

func withSkipVerify() option {
	return func(s *lib.State) {
		//nolint:gosec // simulates --insecure-skip-tls-verify
		s.TLSConfig = &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS13}
	}
}

// newRuntime returns an env still in the init context.
func newRuntime(t *testing.T) *env {
	t.Helper()

	srv, err := testbe.NewServerOnPort(0)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, srv.Close()) })

	rt := modulestest.NewRuntime(t)
	require.NoError(t, rt.SetupModuleSystem(map[string]any{
		"k6/x/webtransport": new(wt.RootModule),
	}, nil, nil))

	_, err = rt.RunOnEventLoop(`globalThis.wt = require("k6/x/webtransport");`)
	require.NoError(t, err)

	conn, ok := new(wt.RootModule).NewModuleInstance(rt.VU).(*wt.Connection)
	require.True(t, ok)

	return &env{
		t:       t,
		rt:      rt,
		srv:     srv,
		conn:    conn,
		samples: make(chan metrics.SampleContainer, 1000),
	}
}

// newEnv returns an env inside a VU context that trusts the test backend.
func newEnv(t *testing.T, opts ...option) *env {
	t.Helper()

	e := newRuntime(t)

	state := &lib.State{
		Samples:   e.samples,
		Tags:      lib.NewVUStateTags(e.rt.VU.InitEnv().Registry.RootTagSet()),
		TLSConfig: e.srv.TLSClientConfig(),
	}
	for _, o := range opts {
		o(state)
	}

	e.rt.MoveToVUContext(state)
	t.Cleanup(func() { _ = e.conn.Close() })

	return e
}

func (e *env) run(js string) error {
	_, err := e.rt.RunOnEventLoop(js)

	return err
}

func (e *env) connect() {
	e.t.Helper()

	ok, err := e.conn.Connect(e.srv.URL)
	require.NoError(e.t, err)
	require.True(e.t, ok)
}

func (e *env) openStream() int64 {
	e.t.Helper()

	id, err := e.conn.OpenStream()
	require.NoError(e.t, err)

	return id
}

// collect drains the pushed samples, grouped by metric name in push order.
func (e *env) collect() map[string][]metrics.Sample {
	out := map[string][]metrics.Sample{}

	for {
		select {
		case sc := <-e.samples:
			for _, s := range sc.GetSamples() {
				out[s.Metric.Name] = append(out[s.Metric.Name], s)
			}
		default:
			return out
		}
	}
}

func tagOf(t *testing.T, s metrics.Sample, key string) string {
	t.Helper()

	v, ok := s.Tags.Get(key)
	require.True(t, ok, "missing tag %q", key)

	return v
}

// requireOneError asserts exactly one webtransport_errors sample with the given tags.
func requireOneError(t *testing.T, got map[string][]metrics.Sample, op, kind string) {
	t.Helper()

	errs := got["webtransport_errors"]
	require.Len(t, errs, 1)
	require.Equal(t, op, tagOf(t, errs[0], "op"))

	if kind != "" {
		require.Equal(t, kind, tagOf(t, errs[0], "kind"))
	}
}

const jsHelpers = `
function expectThrow(fn, text) {
	try {
		fn();
	} catch (e) {
		if (!String(e).includes(text)) {
			throw new Error("expected error containing '" + text + "', got: " + e);
		}
		return;
	}
	throw new Error("expected an error containing '" + text + "'");
}
`
