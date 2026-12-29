#!/bin/sh
# Check the installed system before exporting it to the Talos VM.
set -eu

test "$(id -u desktop)" = 1000
test "$(getent passwd desktop | cut -d: -f6)" = /home/desktop
for group in $(id -nG desktop); do
    case "$group" in
    desktop | video | render | audio) ;;
    *)
        echo "Unexpected desktop group $group" >&2
        exit 1
        ;;
    esac
done
test -x /usr/lib/systemd/systemd
test -x /usr/lib/systemd/systemd-logind
test -x /usr/sbin/gdm3
test /etc/systemd/system/display-manager.service -ef /usr/lib/systemd/system/gdm.service
test -x /usr/bin/gnome-shell
test -s /usr/share/wayland-sessions/gnome.desktop
test -s /usr/lib/x86_64-linux-gnu/dri/swrast_dri.so
grep -qx 'AutomaticLoginEnable=True' /etc/gdm3/custom.conf
grep -qx 'AutomaticLogin=desktop' /etc/gdm3/custom.conf
test ! -s /etc/machine-id
