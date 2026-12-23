package source

import (
	"strings"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/spec"
)

// source is a node with a body, and the other nodes of its load.
func source(body spec.Opaque, node map[string]spec.KindNode) spec.ValidateInput {
	body["description"] = "d"
	for name, n := range node {
		if n.Identity == "" {
			n.Identity = spec.Ref(name)
		}
		if n.Reference == nil {
			n.Reference = map[string]spec.Ref{}
		}
		node[name] = n
	}
	return spec.ValidateInput{Identity: "ns.base", Body: body, Reference: map[string]spec.Ref{}, Repo_root: "/repo", Node: node, Stack: map[string][]spec.Ref{}}
}

func from(kind spec.Word, written string, linked spec.Ref) spec.KindNode {
	return spec.KindNode{Kind: kind, Body: spec.Opaque{"description": "d", "from": written}, Reference: map[string]spec.Ref{written: linked}}
}

func TestASourceThatSomethingStartsFromNamesAnOS(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	node := func() map[string]spec.KindNode {
		return map[string]spec.KindNode{
			"a": from("candy", "lib.base", "ns.base"), "b": from("pod", "base", "ns.base"),
			"c": from("vm", "base", "ns.base"), "d": from("agent", "base", "ns.base"),
			"other": from("candy", "base", "base"), // the same name in another project
			"disk":  from("volume", "base", "ns.base"),
			"plain": {Kind: "candy", Body: spec.Opaque{"description": "d"}},
			"user":  {Kind: "kubernetes", Body: spec.Opaque{"from": 7, "later": true}},
		}
	}
	got, failed := plugintest.Validate(t.Context(), t, plugin, "source", source(spec.Opaque{"oci": "quay.io/x"}, node()))
	if failed != "" || len(got) != 4 {
		t.Fatalf("%v, %q, want one message for each of a, b, c and d", got, failed)
	}
	for i, start := range []string{"the box a ", "the pod b ", "the vm c ", "the agent d "} {
		if m := got[i]; !strings.HasPrefix(m.Message, start) || !strings.Contains(m.Message, "ns.base") || !strings.Contains(m.Message, "D-VAL-19") || m.Path != "ns.base" {
			t.Errorf("message %d = %+v, want one about %q", i, m, start)
		}
	}
	got, failed = plugintest.Validate(t.Context(), t, plugin, "source", source(spec.Opaque{"oci": "quay.io/x", "os": "arch"}, node()))
	if failed != "" || len(got) != 0 {
		t.Errorf("with an os: %v, %q", got, failed)
	}
}

func TestASourceIsNoPublishedBox(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	box := func(identity spec.Ref, registry spec.ImageRegistry) spec.KindNode {
		b := from("candy", "arch", "arch")
		b.Identity, b.Image_registry = identity, registry
		return b
	}
	pod, candy := box("web", "ghcr.io/o"), box("web", "ghcr.io/o")
	pod.Kind = "pod"
	delete(candy.Body, "from")
	for _, c := range []struct {
		image string
		node  spec.KindNode
		wrong bool
	}{
		{"ghcr.io/o/web", box("web", "ghcr.io/o"), true},
		{"ghcr.io/o/web:2026.1", box("web", "ghcr.io/o"), true},
		{"ghcr.io/o/web:1@sha256:" + strings.Repeat("a", 64), box("web", "ghcr.io/o"), true},
		{"localhost:5000/web", box("web", "localhost:5000"), true},
		{"ghcr.io/o/app--web:1", box("app.web", "ghcr.io/o"), true}, // an inner box, by its foreign name
		{"ghcr.io/o/web2", box("web", "ghcr.io/o"), false},
		{"ghcr.io/o/web", box("web", "mirror.example.com/o"), false}, // the machine publishes elsewhere
		{"ghcr.io/o/web", box("web", ""), false},                     // published nowhere
		{"ghcr.io/o/web", pod, false},
		{"ghcr.io/o/web", candy, false},
	} {
		got, failed := plugintest.Validate(t.Context(), t, plugin, "source", source(spec.Opaque{"oci": c.image, "os": "arch"}, map[string]spec.KindNode{"lib.web": c.node}))
		if failed != "" || len(got) > 1 || (len(got) == 1) != c.wrong {
			t.Errorf("%s beside %+v: %v, %q", c.image, c.node, got, failed)
		}
		if len(got) == 1 && (!strings.Contains(got[0].Message, "lib.web") || !strings.Contains(got[0].Message, "ns.base") || !strings.Contains(got[0].Message, "D-VAL-22")) {
			t.Errorf("message %q", got[0].Message)
		}
	}
}

// TestAnotherNodesFieldIsHeldToItsDefinition: a `from:` that is no name ends the call with an error that
// names both nodes, and is never skipped (D-ROLE-8).
func TestAnotherNodesFieldIsHeldToItsDefinition(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	for _, wrong := range []any{7, "Not A Name", []any{"base"}} {
		n := spec.KindNode{Kind: "vm", Body: spec.Opaque{"from": wrong}}
		got, failed := plugintest.Validate(t.Context(), t, plugin, "source", source(spec.Opaque{"oci": "quay.io/x"}, map[string]spec.KindNode{"machine": n}))
		if len(got) != 0 || !strings.Contains(failed, "invalid") || !strings.Contains(failed, "machine") || !strings.Contains(failed, "ns.base") {
			t.Errorf("from: %v: %v, %q", wrong, got, failed)
		}
	}
}
