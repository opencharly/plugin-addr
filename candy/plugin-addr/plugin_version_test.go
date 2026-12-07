package addr

import (
	"context"
	"testing"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
)

// TestNewMetaServesTheDerivedVersion proves the plugin no longer carries a literal: the wire
// version Describe reports is the sdk's derived identity. With a builder-injected PluginVersion it
// is that value verbatim; without one it is the derivation's honest fallback. The test compiles
// only against the derived-version sdk, so its green is the cutover's proof in this plugin.
func TestNewMetaServesTheDerivedVersion(t *testing.T) {
	old := sdk.PluginVersion
	defer func() { sdk.PluginVersion = old }()

	sdk.PluginVersion = "vTEST-addrs"
	caps, err := NewMeta().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
	if got := caps.GetCalver(); got != "vTEST-addrs" {
		t.Fatalf("Describe Calver = %q, want the injected vTEST-addrs", got)
	}
}
