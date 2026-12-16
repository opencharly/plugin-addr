// Package addr is the importable, COMPILED-IN host-coupled `addr` check verb: an
// outside-in TCP reachability probe of a host:port — in-container `nc` under
// charly check box, a host-side dial under charly check live. It implements
// kit.CheckVerbProvider — RunVerb runs the probe via the live kit.CheckContext.
// Relocated out of charly's module (formerly charly/plugin/builtins/addr +
// charly/plugin_addr.go) onto the sdk/kit contract; COMPILED-IN-ONLY.
package addr

import (
	"context"
	"embed"
	"fmt"
	"net"

	"github.com/opencharly/plugin-addr/candy/plugin-addr/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/shellquote"
	"github.com/opencharly/spec/spec"
)

//go:embed schema/*.cue
var schemaFS embed.FS

// NewCheckVerb returns the addr verb as a kit.CheckVerbProvider for compiled-in registration.
func NewCheckVerb() kit.CheckVerbProvider { return verb{} }

// NewMeta advertises verb:addr (plugin_input #AddrInput) + the embedded CUE schema, via
// sdk.NewMeta — the ONE meta both placements use (compiled-in registerCompiledCheckVerb reads
// it via Describe; cmd/serve serves it out-of-process), so a kit candy has the SAME
// NewCheckVerb()+NewMeta() shape as every pb-provider plugin (R3).
func NewMeta() *sdk.Meta {
	return sdk.NewMeta([]sdk.ProvidedCapability{{Class: "verb", Word: "addr", InputDef: "#AddrInput"}},
		schemaFS)
}

type verb struct{}

func (verb) Reserved() string { return "addr" }

// RunVerb runs the reachability probe via the live CheckContext. Mirrors the former
// r.runAddr exactly (in-container nc under ModeBox, host-side dial under ModeLive).
func (verb) RunVerb(ctx context.Context, cc kit.CheckContext, step *spec.Step) spec.CheckOutput {
	var in params.AddrInput
	fields, _ := step.Input.(map[string]any)
	kit.DecodeInput(fields, &in)

	wantReachable := true
	if in.Reachable != nil {
		wantReachable = *in.Reachable
	}
	if cc.Mode() == kit.ModeBox {
		host, port := splitHostPort(in.Addr)
		probe := fmt.Sprintf(`nc -z -w %d %s %s 2>/dev/null`, 3, shellquote.ShellQuote(host), shellquote.ShellQuote(port))
		_, _, exit, err := cc.Exec().RunCapture(ctx, probe)
		if err != nil {
			return kit.Failf("probe: %v", err)
		}
		reachable := exit == 0
		if reachable != wantReachable {
			return kit.Failf("reachable=%v, want %v", reachable, wantReachable)
		}
		return kit.Observe(fmt.Sprintf("reachable=%v", reachable))
	}
	conn, err := net.DialTimeout("tcp", in.Addr, cc.DialTimeout())
	reachable := err == nil
	if reachable {
		_ = conn.Close()
	}
	if reachable != wantReachable {
		return kit.Failf("reachable=%v (err: %v), want %v", reachable, err, wantReachable)
	}
	return kit.Observe(fmt.Sprintf("reachable=%v", reachable))
}

func splitHostPort(s string) (string, string) {
	if h, p, err := net.SplitHostPort(s); err == nil {
		return h, p
	}
	return s, ""
}
