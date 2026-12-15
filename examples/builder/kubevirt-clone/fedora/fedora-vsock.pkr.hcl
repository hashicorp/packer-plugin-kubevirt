# Copyright (c) Red Hat, Inc.
# SPDX-License-Identifier: MPL-2.0

# Clones a Fedora volume and provisions it over VSOCK instead of a port
# forward. Requires permission to `get` the `virtualmachineinstances/vsock`
# subresource, and a guest that accepts SSH on VSOCK port 22 (systemd 256 or
# later does it through systemd-ssh-generator).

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

variable "namespace" {
  type    = string
  default = "images"
}

variable "source_volume_name" {
  type    = string
  default = "fedora-base"
}

variable "source_volume_namespace" {
  type    = string
  default = "images"
}

source "kubevirt-clone" "fedora-vsock" {

  kube_config = var.kube_config
  # Name of the output DV
  name = "fedora-vsock"
  # Namespace of the output DV
  namespace = var.namespace

  # Name of DV to be cloned
  source_volume_name = var.source_volume_name
  # Name namespace where the DV to be cloned lives
  source_volume_namespace = var.source_volume_namespace

  disk_size     = "10Gi"
  instance_type = "o1.medium"
  preference    = "fedora"

  # Labels of the resulting DataVolume and DataSource
  labels = {
    "stage" = "customized"
  }

  networks {
    name = "default"

    pod {}
  }

  # Inject cloud-init credentials via media
  media_content = {
    "user-data" = <<-EOF
      #cloud-config
      chpasswd:
        expire: false
      password: password
      user: fedora
      ssh_pwauth: true
    EOF
    "meta-data" = <<-EOF
      instance-id: fedora-vsock
      local-hostname: fedora-vsock
    EOF
  }
  media_label = "cidata"

  communicator           = "ssh"
  communicator_transport = "vsock"
  ssh_username           = "fedora"
  ssh_password           = "password"
  ssh_timeout            = "10m"
}

build {
  sources = ["source.kubevirt-clone.fedora-vsock"]

  provisioner "shell" {
    inline = [
      "echo 'Clone builder provisioner ran successfully over VSOCK'",
      "uname -a",
    ]
  }
}
