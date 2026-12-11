text
lang en_US.UTF-8
keyboard us
timezone UTC --utc
network --device=link --bootproto=dhcp --activate
url --mirrorlist="https://mirrors.fedoraproject.org/mirrorlist?repo=fedora-44&arch=x86_64"
repo --name=updates --mirrorlist="https://mirrors.fedoraproject.org/mirrorlist?repo=updates-released-f44&arch=x86_64"
firstboot --disable
rootpw --lock
user --name=packer --groups=wheel --lock
firewall --enabled --service=ssh
selinux --enforcing
services --enabled=sshd,cloud-init-local,cloud-init-network,cloud-config,cloud-final,xe-linux-distribution
clearpart --all --initlabel
autopart --type=plain --nohome
reboot --eject

%packages
@core
cloud-init
openssh-server
sudo
xe-guest-utilities-latest
%end

%post --erroronfail
set -eu
for argument in $(cat /proc/cmdline); do
    case "$argument" in
        packer.sshkey=*)
            install -d -m 0700 -o packer -g packer /home/packer/.ssh
            printf '%s' "${argument#packer.sshkey=}" | base64 --decode > /home/packer/.ssh/authorized_keys
            printf '\n' >> /home/packer/.ssh/authorized_keys
            chown packer:packer /home/packer/.ssh/authorized_keys
            chmod 0600 /home/packer/.ssh/authorized_keys
            restorecon -R /home/packer/.ssh
            printf 'packer ALL=(ALL) NOPASSWD: ALL\n' > /etc/sudoers.d/packer
            chmod 0440 /etc/sudoers.d/packer
            exit 0
            ;;
    esac
done
printf '%s\n' 'Missing Packer build SSH public key' >&2
exit 1
%end
