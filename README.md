# plugin-source

The kind `source`: an external image or disk that charly did not build, and that something else starts from.

## What it provides

- `kind:source` — one node for one external image or disk. A box, a deployment (`pod`, `vm`, `agent`) or a
  volume starts from it by naming it in `from:`.

A source has exactly one origin. Two origins, or none, are an error:

| Origin | What it is | Written as |
|---|---|---|
| `oci` | an image of a container registry | the full image name with its registry |
| `disk` | a disk image to download | `url`, and `sha256` to check it |
| `iso` | an installer to download | `url`, `sha256`, and `config` for the installer's own answer file |
| `bootstrap` | a root filesystem made from nothing | `builder`, the `builder` node that makes it, and `package` |

`description` is required. `os` names the `os` node of the operating system inside, and it is required as soon
as a box, a `pod`, a `vm` or an `agent` starts from the source. It may be left out only while nothing but
volumes start from it.

It is an error when an `oci` source names the image that a box of the same repository is published as. Name the
box itself in `from:` instead, because charly builds it from its recipe.

## Use it

The kind is part of the charly binary. This `charly.yml` is complete:

```yaml
repo: example/demo                  # the GitHub owner and name of your repository

fedora-image:                       # the source
  source:
    description: The Fedora base image.
    oci: quay.io/fedora/fedora:44
    os: fedora                      # the next node

fedora:                             # the operating system, of the kind `os`
  os:
    description: Fedora Linux.
    family: fedora
    package_manager: dnf            # or apt, pacman, zypper
    init: {container: supervisord, system: systemd}
supervisord: {init: {description: Runs services in a container., format: supervisord}}
systemd: {init: {description: Runs services on a booted system., format: systemd}}

my-box:                             # a box is the one node without a kind word
  description: A box that starts from the source.
  from: fedora-image
```

Run `charly box validate` in the directory of that `charly.yml`. It checks every node of the file, not only the
boxes. It ends with exit code 0, or names the file, the line and the mistake.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-source/plugin-source/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
