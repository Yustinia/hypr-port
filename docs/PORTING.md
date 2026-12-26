# ROM Porting Guide

## Legend

- `host`: Device
- `port`: ROM being ported for the host
- `@`: Indicates an overwrite. If omitted, do not overwrite.

---

## 1. Extract Host Images

Unpack `super.img` or `payload.bin` of the host to obtain the following images:

- `odm.img`
- `vendor.img`
- `product.img`
- `system_ext.img`

## 2. Extract Port Images

Unpack `super.img` or `payload.bin` of the port to obtain the following images:

- `product.img`
- `system.img`
- `system_ext.img`
- `mi_ext.img`

These images would typically be in EROFS.

---

## 3. Port Files and Configurations

1. Copy host `/product/etc/device_features/munch.xml` to port `/product/etc/device_features/`.

2. **Overwrite:** Copy host `/product/etc/displayconfig/` to port `/product/etc/displayconfig/`.

3. Copy host files `/product/etc/permissions/` to port `/product/etc/permissions/`.

4. Replace all port codenames in `/mi_ext/etc/build.prop` with the host codename.

5. Append port `/mi_ext/etc/build.prop` contents to `/product/etc/build.prop`.

6. Replace all port codenames in `/product/etc/build.prop` with the host codename.

7. Merge the following port directories:

    - Port `/mi_ext/product` → Port `/product`
    - Port `/mi_ext/system` → Port `/system`
    - Port `/mi_ext/system_ext` → Port `/system_ext`

8. Merge port `/mi_ext/vendor` to host `/vendor`.

9. Add host screen density props from `/product/etc/build.prop` to port `/product/etc/build.prop`:

    ```properties
    ro.sf.lcd_density=440
    persist.miui.density_v2=440
    ```

10. Merge port `/product/pangu/system` to port `/system`.

---

## 4. Overwrite Host Files

The following operations are overwrites (`@`):

1. Copy host `/system_ext/apex` to port `/system_ext/apex`.

2. Copy the following host `/product/overlay/` files to port `/product/overlay/`:

    - `AospFrameworkResOverlay`
    - `DevicesAndroidOverlay`
    - `DevicesOverlay`
    - `MiuiFrameworkResOverlay`

3. Copy host `/product/app/Biometric` to port `/product/app`.

4. Copy host `/product/priv-app/MiuiCamera` to port `/product/priv-app`.

---

## 5. Optional Google Services

Optionally, add host `/product/priv-app/Phonesky` to port `/product/priv-app` if you value Google services.

---

## 6. Debloating

1. Move port `/product/data-app` to `/product/priv-app`.

2. Debloat the port `/app` and `/priv-app` of `/product`.

---

## 7. Repack Images to EXT4

### Host Images

Repack the following host images to EXT4:

- `odm.img`
- `vendor.img`

### Port Images

Repack the following port images to EXT4:

- `product.img`
- `system.img`
- `system_ext.img`
- `mi_ext.img`

---

## 8. Super Image Size Limit

If the total filesize of all 6 images exceeds the `8.5GiB` limit of `super.img`, trim using:

```bash
resize2fs -M <image>;
```

If it's not enough, debloat more.

---

## 9. Repack Super Image

Repack all 6 images to `super.img`.
