# Copyright (c) Red Hat, Inc.
# SPDX-License-Identifier: MPL-2.0

# Installs Fedora from an ISO and provisions it over VSOCK instead of a port
# forward. Requires permission to `get` the `virtualmachineinstances/vsock`
# subresource, and a guest that accepts SSH on VSOCK port 22: Fedora's
# systemd (256 or later) does it through systemd-ssh-generator once sshd is
# installed, which ks.cfg does.

packer {
  required_plugins {
    kubevirt = {
      source  = "github.com/hashicorp/kubevirt"
      version = ">= 1.1.0"
    }
  }
}

variable "kube_config" {
  type    = string
  default = "${env("KUBECONFIG")}"
}

source "kubevirt-iso" "fedora-vsock" {
  kube_config = var.kube_config
  name        = "fedora-42-vsock"
  namespace   = "images"

  iso_volume_name = "fedora-42-x86-64-iso"

  disk_size     = "10Gi"
  instance_type = "o1.medium"
  preference    = "fedora"
  os_type       = "linux"

  networks {
    name = "default"

    pod {}
  }

  media_files = [
    "./ks.cfg"
  ]

  boot_command = [
    "<up>e",                            # Modify GRUB entry
    "<down><down><end>",                # Navigate to kernel line
    " inst.ks=hd:LABEL=OEMDRV:/ks.cfg", # Set kickstart file location
    "<leftCtrlOn>x<leftCtrlOff>"        # Boot with modified command line
  ]
  boot_wait = "10s"

  # This builder defaults to no communicator: set "ssh" to use VSOCK.
  communicator           = "ssh"
  communicator_transport = "vsock"
  ssh_username           = "user"
  ssh_password           = "root"
  ssh_timeout            = "30m"
}

build {
  sources = ["source.kubevirt-iso.fedora-vsock"]

  provisioner "shell" {
    inline = [
      "echo 'Provisioned over VSOCK'",
    ]
  }
}
