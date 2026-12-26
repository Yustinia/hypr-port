#!/usr/bin/env bash

BIN_DIR=../bin/

erofs_extract ()
{
    "$BIN_DIR/extact.erofs" \
        -i "$IMAGE" \
        -o "$OUTPUT_DIR" \
        -x
}

make_ext4 ()
{
    "$BIN_DIR/make_ext4" \
        -J -T -1 \
        -S "$FILE_CONTEXT" \
        -C "$FS_CONFIG" \
        -l "$SIZE" \
        -L "$LABEL" \
        -a "$MOUNT_POINT" \
        "$OUTPUT_IMAGE" \
        "$IMAGE_DIR"
}

verify_e2fsck ()
{
    "$BIN_DIR/e2fsck" \
        -f -y \
        "$IMAGE"
}

super_unpack() 
{
    local partition="${IMAGE}_a"

    "$BIN_DIR/lpunpack" \
        -p "$partition" \
        "$SUPER" \
        "$OUTPUR_DIR" || return $?

    mv -f -- \
       "$OUTPUT_DIR/${partition}.img" \
       "$OUTPUT_DIR/${IMAGE}.img"
}

sparse_to_raw() 
{
    "$BIN_DIR/simg2img" "$@"
}
