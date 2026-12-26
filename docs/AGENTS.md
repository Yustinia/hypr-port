# AGENTS.md

## Project

`hypr-port` is a Go program that automates porting HyperOS to the POCO F4 (`munch`).

- **host:** the target device, `munch`
- **port:** the donor ROM being ported to the host
- **Input:** `payload.bin`, `super.img` (raw or sparse) or partition images
- **Output:** a `super.img` in `out/`. A flashable ROM ZIP is out of scope.
- **Interfaces (later):** a TUI and a WebUI, using Go, JS/TS, HTML and S/CSS

Only `munch` is supported for now.

## Layout

| Path              | Purpose                                   |
| ----------------- | ----------------------------------------- |
| `src/main.go`     | Entry point                               |
| `internal/`       | Program packages                          |
| `internal/tools/` | One Go file per external binary           |
| `bin/`            | External binaries                         |
| `work/`           | Input folders, named `host_*` or `port_*` |
| `out/`            | Final output                              |
| `docs/`           | Documentation                             |

A work folder after extraction:

```
work/port_warsaw/
├── product.img      original
├── product/         extracted files
└── config/          fs_config, file_contexts, fs_options
```

The host and port selection menus list only folders with the matching prefix.

## Working rules

- Work on one milestone at a time.
- Do not add functions, methods, data structures or files until they are used.
- Write readable code. Avoid clever one-liners.
- Call binaries directly from Go. Do not depend on shell scripts.

## Porting rules

`docs/PORTING.md` is the source of truth. A TOML file will declare the operations that carry it out. Its format is not final. If they disagree, `PORTING.md` wins.

Clarifications to `PORTING.md`:

- Without `@`, never overwrite.
- For `apex` and `displayconfig`, overwrite matching files and keep the other port files.
- For `Biometric` and `MiuiCamera`, replace the whole folder.
- Replace codenames by whole token, such as `pudding_global` to `munch_global`.
- Port `/system` means `system/system` inside `system.img`.
- After merging, only `etc` should remain in `mi_ext`.
- Use a density of `440` for now.
- To debloat, read each APK's package name with `aapt` or `aapt2`. If it is listed, remove its whole app folder.

In the TOML, mark which ROM a path belongs to with `host:` or `port:`.

## Invariants

- Never modify the original input images.
- Clear previous extracted output before extracting again.
- Keep ownership, mode, capabilities and SELinux labels for every file, including copied and merged ones.
- The `super` limit is 8.5 GiB (9,126,805,504 bytes). Usable space may be lower, so read the layout with `lpdump`.
- If the images do not fit, stop and report the sizes.
- Report which tool, image and step failed.

## Tool notes

See `docs/BINARY.md` for usage.

- `make_ext4fs -a` is the Android mount point, not a path on the PC.
- Build EXT4 images with spare space, then shrink them with `resize2fs -M`.
- Run `e2fsck -f -y` after building and resizing.
- `e2fsck` exit code `1` means errors were corrected. It is not a failure.

## Environment

Arch Linux is primary. NixOS is secondary and uses `flake.nix`.
