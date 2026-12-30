"""System and user unit links for the unpacked Ubuntu desktop packages."""

visibility(["//projects/kubernetes_desktop/gnome"])

# Talos owns the guest devices and serial console.
_MASKED = [
    "console-getty.service",
    "getty@.service",
    "proc-sys-fs-binfmt_misc.mount",
    "serial-getty@.service",
    "systemd-binfmt.service",
    "systemd-udev-trigger.service",
    "systemd-udevd-control.socket",
    "systemd-udevd-kernel.socket",
    "systemd-udevd.service",
]

GNOME_LINKS = {
    "etc/gdm3/greeter.dconf-defaults": "/usr/share/gdm/greeter.dconf-defaults",
    "etc/systemd/system/default.target": "/usr/lib/systemd/system/graphical.target",
    "etc/systemd/system/display-manager.service": "/usr/lib/systemd/system/gdm.service",
    "etc/systemd/system/gdm.service.requires/desktop-setup.service": "/etc/systemd/system/desktop-setup.service",
    "etc/systemd/system/graphical.target.wants/accounts-daemon.service": "/usr/lib/systemd/system/accounts-daemon.service",
    "usr/share/gnome-shell/gdm-theme.gresource": "/usr/share/gnome-shell/gnome-shell-theme.gresource",
    "usr/share/icons/default/index.theme": "/usr/share/icons/Adwaita/cursor.theme",
} | {
    "etc/systemd/system/%s.service.d/talos.conf" % service: "/etc/systemd/desktop-private-users.conf"
    for service in ["colord", "upower"]
} | {
    "etc/systemd/system/" + unit: "/dev/null"
    for unit in _MASKED
} | {
    "etc/systemd/user/%s.wants/%s" % (target, unit): "/usr/lib/systemd/user/" + unit
    for target, unit in [
        ("default.target", "filter-chain.service"),
        ("default.target", "pipewire-pulse.service"),
        ("default.target", "pipewire.service"),
        ("graphical-session-pre.target", "xdg-desktop-portal-rewrite-launchers.service"),
        ("pipewire.service", "wireplumber.service"),
        ("sockets.target", "pipewire-pulse.socket"),
        ("sockets.target", "pipewire.socket"),
    ]
}
