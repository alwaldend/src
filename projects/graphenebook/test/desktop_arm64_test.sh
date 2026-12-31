#!/bin/bash
set -eu

# The output files all live under the same Soong product directory.
cd "$(dirname "$1")"
# ELF e_machine is EM_AARCH64, little endian.
[[ $(od -An -tx1 -j18 -N2 system/bin/app_process64) == " b7 00" ]]
grep -qF ' /system/framework/framework.jar' installed-files.txt
grep -qF ' /system_ext/priv-app/SystemUI/SystemUI.apk' installed-files-system_ext.txt
grep -qF ' /system_ext/priv-app/Launcher3QuickStep/Launcher3QuickStep.apk' installed-files-system_ext.txt
grep -qF ' /system_ext/priv-app/SetupWizard2/SetupWizard2.apk' installed-files-system_ext.txt
grep -qF ' /product/app/Auditor/Auditor.apk' installed-files-product.txt
grep -qF ' /product/priv-app/AppStore/AppStore.apk' installed-files-product.txt
grep -qF ' /product/overlay/DocumentsUIDesktopCuttlefishOverlay.apk' installed-files-product.txt
grep -qF ' /product/overlay/MediaProviderDesktopCuttlefishOverlay.apk' installed-files-product.txt

# The kernel loop driver needs raw EROFS partitions, not sparse containers.
for image in system system_ext product vendor odm system_dlkm vendor_dlkm odm_dlkm; do
    [[ $(od -An -tx1 -j1024 -N4 "$image.img") == " e2 e1 f5 e0" ]]
done
