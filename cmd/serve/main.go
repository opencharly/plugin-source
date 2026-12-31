// Command serve runs the plugin as a process of its own, on the descriptors core hands it.
package main

import (
	"github.com/opencharly/plugin-source"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Serve(source.NewServer()) }
