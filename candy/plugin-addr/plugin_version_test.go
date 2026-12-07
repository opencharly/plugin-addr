package addr

import (
	"context"
	"testing"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
)

// TestNewMetaServesTheDerivedVersion pins the contract this plugin relies on:
// NewMeta takes no CalVer, and Describe serves the identity the build injects.
func TestNewMetaServesTheDerivedVersion(t *testing.T) {
	old := sdk.PluginVersion
	defer func() { sdk.PluginVersion = old }()
	sdk.PluginVersion = "vTEST-wave"

	// sdk.Version is the derivation the constructor serves; it exists from the sdk
	// release this module pins, so the test does not build without that pin.
	if got := sdk.Version(); got != "vTEST-wave" {
		t.Fatalf("sdk.Version() = %q, want the injected version vTEST-wave", got)
	}

	caps, err := NewMeta().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
	if got := caps.GetCalver(); got != "vTEST-wave" {
		t.Fatalf("Describe Calver = %q, want the injected version vTEST-wave", got)
	}
}
