# Tools

External binaries used to port HyperOS to the POCO F4 (`munch`).

- **host**: the target device (`munch`)
- **port**: the donor ROM being ported to the host
- Porting rules are in `PORTING.md`. The output is a `super.img` with EXT4 partitions.

## Pipeline order

| Step | Stage                       | Tools                                              |
| ---- | --------------------------- | -------------------------------------------------- |
| 1    | Unpack the ROM              | `payload-dumper-go`, or `simg2img` then `lpunpack` |
| 2    | Record the `super` layout   | `lpdump`                                           |
| 3    | Extract the EROFS images    | `extract.erofs`                                    |
| 4    | Apply the porting rules     | `aapt` / `aapt2` (debloat only)                    |
| 5    | Fill missing config entries | `gen_fs-config`, `gen_file-contexts`               |
| 6    | Build the EXT4 images       | `make_ext4fs`                                      |
| 7    | Check, shrink, check again  | `e2fsck`, `resize2fs`                              |
| 8    | Verify the images           | `debugfs`, `tune2fs`                               |
| 9    | Pack `super.img`            | `lpmake`                                           |

## Unpacking

### `payload-dumper-go`

- **Does:** extracts partition images from a `payload.bin`.
- **Role:** step 1, when the ROM ships as `payload.bin`. Applies to host and port.

### `simg2img`

- **Does:** converts an Android sparse image to a raw image.
- **Role:** step 1, only if `super.img` is sparse. Skip it for raw images.

### `lpdump`

- **Does:** prints the metadata of a `super` partition: size, groups, partitions, slots.
- **Role:** step 2. The host's values are the reference for `lpmake`. Do not hardcode or guess them.

### `lpunpack`

- **Does:** splits a raw `super.img` into partition images.
- **Role:** step 1, when the ROM ships as `super.img`.

### `extract.erofs`

- **Does:** extracts the files from an EROFS image, plus `fs_config`, `file_contexts` and `fs_options`.
- **Role:** step 3. The config files preserve Android ownership, modes, capabilities and SELinux labels.

## Modifying

### `aapt` / `aapt2`

- **Does:** reads information from an APK, including its package name.
- **Role:** step 4. Match each APK under `/product/app` and `/product/priv-app` against the debloat list.
- **Commands:** `aapt dump badging <apk>` or `aapt2 dump packagename <apk>`

### `gen_fs-config`

- **Does:** adds missing `fs_config` entries (owner, group, mode), based on file location.
- **Role:** step 5, fallback only.

### `gen_file-contexts`

- **Does:** adds missing `file_contexts` entries (SELinux label), based on file location.
- **Role:** step 5, fallback only. `--vbin` and `--sbin` set the labels for `bin` files.

**Rule for both:** first copy the entry from the partition the file came from, adjusting the path. Generate only what is still missing, and log it.

## Building and checking

### `make_ext4fs`

- **Does:** builds an EXT4 image from a folder and its config files.
- **Role:** step 6, for `odm`, `vendor`, `product`, `system`, `system_ext` and `mi_ext`.
- **Notes:** `-a` is the Android mount point, not a folder on the PC. Give a generous `-l` size, then shrink. For `system`, RomTools uses `-L /` with `-a /system`.

### `e2fsck`

- **Does:** checks and repairs ext filesystems.
- **Role:** step 7. Run `-f -y` after building and after resizing. Verify with `-f -n`.
- **Exit codes:** `0` is clean. `1` means errors were corrected, so it is not a failure. `4` or higher needs attention.

### `resize2fs`

- **Does:** resizes ext filesystems. `-M` shrinks to the minimum size.
- **Role:** step 7, to fit the images into `super`. Run `e2fsck -f` first.

### `debugfs`

- **Does:** inspects an ext4 image without mounting it.
- **Role:** step 8. Compare owner, group, mode, label and capabilities against the config files.
- **Command:** `debugfs -R "stat /path/in/image" image.img`

### `tune2fs`

- **Does:** shows or changes ext filesystem settings. `-l` lists the superblock.
- **Role:** step 8, optional. Use it to check block count, inode count, label and features.

## Packing

### `lpmake`

- **Does:** creates a `super.img` from partition images.
- **Role:** step 9. Take the layout from the host's `lpdump` output. Stop if the images do not fit.

## Not needed

### `mkfs.erofs`

- **Does:** builds an EROFS image.
- **Role:** none at present, since the output is EXT4.
