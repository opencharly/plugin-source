# plugin-source

The kind `source`: an external image or disk that a box or a deployment starts from.

## What it provides

- `kind:source` — exactly one origin and the operating system it holds. The origin is an image of a
  registry (`oci`), a disk image (`disk`), an installer (`iso`), or a root filesystem that a builder makes
  (`bootstrap`).

Validation also finds what the fields alone cannot show, and each of these is an error:

- a source without an `os:` that a box, a pod, a virtual machine or an agent starts from. Only a volume may
  start from one;
- a source whose image is the one a box of the project is published as. Start from the box instead, which is
  built from its recipe.

## Use it

The kind is built into charly, so a repository's `charly.yml` names it directly:

```yaml
fedora-image:
  source:
    description: The Fedora base image.
    oci: quay.io/fedora/fedora:44
    os: fedora          # the `os` node that says how packages are installed

my-box:
  description: A box that starts from it.
  from: fedora-image
```

`charly box validate`, run in the repository's root, checks it.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-source/plugin-source/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
