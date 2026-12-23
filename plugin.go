// Package source serves the kind `source`: an external image or disk that a box or a deployment starts
// from. `validate` holds a node to the nodes that start from it and to the boxes of the load (D-VAL-19,
// D-VAL-22).
//
// Core calls NewServer in its own process for the copy its binary carries, and cmd/serve starts the
// same server as a process of its own (D-CORE-4, D-PROTO-3).
package source

import (
	"embed"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
)

//go:embed schema cue.mod
var schema embed.FS

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer {
	return sdk.NewKindServer("github.com/opencharly/plugin-source", schema, "schema", map[string]sdk.KindRules{"source": rules})
}
