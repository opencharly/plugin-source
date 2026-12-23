package source

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/opencharly/sdk"
	"github.com/opencharly/spec/spec"
)

// starts names the kinds whose `from:` needs an operating system, with what a message calls such a node
// (D-VAL-19). A `candy` with `from:` is a box.
var starts = map[spec.Word]string{"candy": "box", "pod": "pod", "vm": "vm", "agent": "agent"}

// rules checks a source against the other nodes of the load: D-VAL-19 for the nodes that start from it, and
// D-VAL-22 for the boxes the load publishes.
func rules(_ context.Context, node spec.ValidateInput) ([]string, error) {
	_, hasOS := node.Body["os"]
	image, _ := node.Body["oci"].(string)
	var broken []string
	for _, at := range slices.Sorted(maps.Keys(node.Node)) {
		other := node.Node[at]
		noun := starts[other.Kind]
		written, ok := other.Body["from"]
		if noun == "" || !ok {
			continue
		}
		from, ok := written.(string)
		if !ok {
			return nil, fmt.Errorf("the `from:` of the %s %s, which %s is compared with, is no name", noun, at, node.Identity)
		}
		if err := sdk.ValidateGenerated("#Ref", from); err != nil {
			return nil, fmt.Errorf("the `from:` of the %s %s, which %s is compared with: %w", noun, at, node.Identity, err)
		}
		if !hasOS && other.Reference[from] == node.Identity {
			broken = append(broken, fmt.Sprintf("the %s %s starts from the source %s, which names no `os` (D-VAL-19)", noun, at, node.Identity))
		}
		if noun == "box" && image != "" && repository(image) == published(other) {
			broken = append(broken, fmt.Sprintf("the source %s has the `oci` repository %s, which is where the box %s is published: start from the box instead (D-VAL-22)",
				node.Identity, repository(image), at))
		}
	}
	return broken, nil
}

// repository is an image reference without its tag and its digest.
func repository(image string) string {
	image, _, _ = strings.Cut(image, "@")
	if tag := strings.LastIndex(image, ":"); tag > strings.LastIndex(image, "/") {
		return image[:tag]
	}
	return image
}

// published is the repository a box's image is published to, empty where its document has no
// `image_registry` (D-CANDY-10). It ends in the box's foreign name (D-NEST-4).
func published(box spec.KindNode) string {
	if box.Image_registry == "" {
		return ""
	}
	return string(box.Image_registry) + "/" + strings.ReplaceAll(string(box.Identity), ".", "--")
}
