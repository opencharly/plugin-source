# DESIGN.md — plugin-source: the kind `source`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the kind `source`, which this repository serves. Its rules have ids of their own, `D-SOURCE-<n>`.

**D-SOURCE-1 The kind `source` is an image or a disk outside charly that a box, a deployment (`pod`, `vm`,
`agent`) or a volume starts from, named in `from:`.** A source has exactly one origin: `oci`, an image of a
container registry; `disk`, a disk image to download; `iso`, an installer to download; or `bootstrap`, a root
filesystem that a `builder` node makes from nothing. Two origins, or none, are an error.

**D-SOURCE-2 A source's `oci` origin is the only image reference a document writes.** Every other field that
names what runs, such as `from:`, names a node of the load; a raw image reference in such a field is an error
naming the field. The `oci` repository of a source, its reference without tag or digest, is never the
published repository of a box of the load (`image_registry` and the box's foreign name): the error names the
source, the repository and the box, for the box itself is named in `from:` instead.

**D-SOURCE-3 `os` names the operating system a source holds**, as an `os` node of the load, and fixes the
package manager, the `os_override:` keys that match, both inits and every form conversion. A source that a
box, `pod`, `vm` or `agent` starts from names an `os`; only a volume may start from a source without one.

**D-SOURCE-4 A `disk` or `iso` origin with a `sha256` is checked against it, and an `oci` origin is an image
reference with a registry, which may carry a tag and a digest (`schema.#ImageRef`).** An `oci`, `disk` or `iso`
origin that carries neither a digest nor a `sha256` resolves to a digest that the state records.

**D-SOURCE-5 The `iso` origin's `config` is the installer's own answer file, which only that installer can
check.** The `bootstrap` origin names the `builder` node that makes the root filesystem, and an optional
`package` list that the root filesystem holds.

## Shapes

`schema/source.cue` holds `#Source` and its alternates `#SourceAlt`, one per origin, with `#SourceFields`
(`description`, `os`), `#ImageRef`, `#SourceIso` and `#SourceBootstrap`.
