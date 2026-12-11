## Design

The Vates ISO builder already supports a `cidata` CD. Put `fedora.ks` on it and
boot Anaconda with `inst.ks=hd:LABEL=cidata:/fedora.ks`. Fedora installs and
enables the Xen guest agent, which reports its address after reboot so Packer
can connect over its normal SSH provisioner path.
