package schema

import "github.com/opencharly/spec/schema"

// #Source — what a box, a deployment or a volume starts from that no recipe of the load makes: exactly one
// origin (D-SOURCE-1), and the `os` it provides (D-SOURCE-3).
#Source: or([for _, a in #SourceAlt {a}])
#SourceAlt: {
	// An image of a container registry.
	oci: {oci!: #ImageRef, #SourceFields...}
	// A disk image to download.
	disk: {disk!: schema.#Download, #SourceFields...}
	// An installer to download.
	iso: {iso!: #SourceIso, #SourceFields...}
	// A root filesystem that a `builder` makes from nothing.
	bootstrap: {bootstrap!: #SourceBootstrap, #SourceFields...}
}

// `os` is required where a box, `pod`, `vm` or `agent` starts from the source, which a rule checks (D-SOURCE-3).
#SourceFields: {description!: schema.#Text, os?: schema.#Ref @ref(os)}

// #ImageRef — a repository with its registry, an optional tag and an optional digest. No other field of a document holds one (D-SOURCE-2).
#ImageRef: =~"^[a-z0-9.-]+(:[0-9]+)?/[a-z0-9._/-]+(:[A-Za-z0-9._-]+)?(@sha256:[0-9a-f]{64})?$"

// #SourceIso — an installer to download. `config` is its own answer file, which only that installer can check.
#SourceIso: {schema.#Download..., config?: schema.#Opaque} // S10: the installer's own answer file

#SourceBootstrap: {builder!: schema.#Ref @ref(builder), package?: schema.#PackageSet}
