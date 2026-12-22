LEGEND:
host — device
port — rom being ported for host
@ — indicates an overwrite, if omitted, do not overwrite

unpack `super.img` or `payload.bin` of host to obtain the images:
`odm.img`
`vendor.img`
`product.img`
`system_ext.img`

unpack `super.img` or `payload.bin` of port to obtain the images:
`product.img`
`system.img`
`system_ext.img`
`mi_ext.img`

these images would typically be in EROFS

copy host `/product/etc/device_features/munch.xml` to port `/product/etc/device_features/`
@ copy host `/product/etc/displayconfig/` to port `/product/etc/displayconfig/`
copy host files `/product/etc/permissions/` to port `/product/etc/permissions/`
replace all port codenames from `/mi_ext/etc/build.prop` to host codename
append port `/mi_ext/etc/build.prop` contents to `/product/etc/build.prop`
replace all port codenames from `/product/etc/build.prop` to host codename
merge port `/mi_ext/product`, `/mi_ext/system`, and `/mi_ext/system_ext` to port `/product`, `/system`, and `/system_ext`
merge port `/mi_ext/vendor` to host `/vendor`
add host screen density props from `/product/etc/build.prop` to port `/product/etc/build.prop`

```
ro.sf.lcd_density=440
persist.miui.density_v2=440
```

merge port `/product/pangu/system` to port `/system`
@ copy host `/system_ext/apex` to port `/system_ext/apex`
@ copy these host `/product/overlay/` files to port `/product/overlay`

```
AospFrameworkResOverlay
DevicesAndroidOverlay
DevicesOverlay
MiuiFrameworkResOverlay
```

@ copy host `/product/app/Biometric` to port `/product/app`
@ copy host `/product/priv-app/MiuiCamera` to port `/product/priv-app`
optionally add host `/product/priv-app/Phonesky` to port `/product/priv-app` if you value Google services
move port `/product/data-app` to port `/product/priv-app`

debloat the port `/app` and `/priv-app` of `/product`

repack the following host images to EXT4:
`odm.img`
`vendor.img`

repack the following port images to EXT4:
`product.img`
`system.img`
`system_ext.img`
`mi_ext.img`

if the total filesize of all 6 images exceed the 8.5GiB limit of `super.img`, trim using `resize2fs -M <image>`, if it's not enough debloat more

repack all 6 images to `super.img`
