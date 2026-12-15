// Copyright (c) Red Hat, Inc.
// SPDX-License-Identifier: MPL-2.0

package clone_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"testing"

	"github.com/hashicorp/packer-plugin-sdk/acctest"

	kubevirttest "github.com/hashicorp/packer-plugin-kubevirt/builder/kubevirt/testing"
)

const (
	testDiskSize = "6Gi"

	testFedoraNamespacePrefix = "packer-acc-clone-fedora-"
	testFedoraSourceDVName    = "fedora-containerdisk"
	testFedoraSourceImage     = "quay.io/containerdisks/fedora:45"
	testFedoraSourceDVSize    = "6Gi"
	testFedoraCloneName       = "fedora-clone-acc"
	testFedoraCloneInstance   = "u1.medium"
	testFedoraClonePreference = "fedora"
	testFedoraCloneSSHUser    = "fedora"
	testFedoraCloneSSHPass    = "password"

	testFedoraVSOCKNamespacePrefix = "packer-acc-clone-fedora-vsock-"
	testFedoraVSOCKCloneName       = "fedora-vsock-clone-acc"

	testUbuntuNamespacePrefix = "packer-acc-clone-ubuntu-"
	testUbuntuSourceDVName    = "ubuntu-containerdisk"
	testUbuntuSourceImage     = "quay.io/containerdisks/ubuntu:24.04"
	testUbuntuSourceDVSize    = "6Gi"
	testUbuntuCloneName       = "ubuntu-clone-acc"
	testUbuntuCloneInstance   = "u1.medium"
	testUbuntuClonePreference = "ubuntu"
	testUbuntuCloneSSHUser    = "ubuntu"
	testUbuntuCloneSSHPass    = "password"
)

func testCloneTemplate(name, namespace, sourceDVName, diskSize, instanceType, preference, sshUser, sshPass, transport, extraUserData, extraInline string) string {
	return fmt.Sprintf(`
source "kubevirt-clone" "test" {
  kube_config = "%s"
  name        = "%s"
  namespace   = "%s"

  source_volume_name      = "%s"
  source_volume_namespace = "%s"

  disk_size     = "%s"
  instance_type = "%s"
  preference    = "%s"

  labels = {
    "packer.io/acceptance-test" = "true"
  }

  networks {
    name = "default"

    pod {}
  }

  communicator           = "ssh"
  communicator_transport = "%s"
  ssh_username           = "%s"
  ssh_password           = "%s"
  ssh_timeout            = "10m"

  media_content = {
    "user-data" = <<-EOF
      #cloud-config
      chpasswd:
        expire: false
      password: %s
      user: %s
      ssh_pwauth: true
      sudo: ['ALL=(ALL) NOPASSWD:ALL']%s
    EOF
    "meta-data" = <<-EOF
      instance-id: %s
      local-hostname: %s
    EOF
  }
  media_label = "cidata"
}

build {
  sources = ["source.kubevirt-clone.test"]

  provisioner "shell" {
    inline = [%s
      "echo 'Acceptance test provisioner ran successfully'",
      "uname -a"
    ]
  }
}
`,
		os.Getenv("KUBECONFIG"),
		name,
		namespace,
		sourceDVName,
		namespace,
		diskSize,
		instanceType,
		preference,
		transport,
		sshUser,
		sshPass,
		sshPass,
		sshUser,
		extraUserData,
		name,
		name,
		extraInline,
	)
}

func runCloneAccTest(t *testing.T, testName, namespace, template, sourceDVName, sourceImage, sourceDVSize, cloneName, instanceType, preference string) {
	kubevirttest.RequireAcceptance(t)
	client := kubevirttest.KubevirtClient(t)

	t.Cleanup(func() {
		kubevirttest.DumpNamespaceOnFailure(t, client, namespace)
		kubevirttest.CleanupBootableVolume(client, namespace, cloneName)
		kubevirttest.CleanupDataVolume(client, namespace, sourceDVName)
		kubevirttest.CleanupNamespace(client, namespace)
	})

	testCase := &acctest.PluginTestCase{
		// Keep the resources of a failed build so that DumpNamespaceOnFailure can
		// collect them; t.Cleanup deletes the namespace afterwards anyway.
		BuildExtraArgs: []string{"-on-error=abort"},
		Name:           testName,
		Template:       template,
		Setup: func() error {
			ctx := context.Background()
			if err := kubevirttest.EnsureNamespace(ctx, client, namespace); err != nil {
				return err
			}
			return kubevirttest.EnsureRegistryDataVolume(ctx, client,
				namespace, sourceDVName, sourceImage, sourceDVSize,
			)
		},
		Check: func(buildCommand *exec.Cmd, logfile string) error {
			if buildCommand.ProcessState.ExitCode() != 0 {
				return fmt.Errorf("packer build failed with exit code %d, check logs at %s",
					buildCommand.ProcessState.ExitCode(), logfile)
			}

			if err := kubevirttest.CheckLogsFromProvisioner(logfile); err != nil {
				return err
			}
			dataVolume, err := kubevirttest.CheckDataVolume(client, namespace, cloneName)
			if err != nil {
				return err
			}
			dataSource, err := kubevirttest.CheckDataSource(client, namespace, cloneName)
			if err != nil {
				return err
			}
			if err := kubevirttest.CheckLabels(dataVolume, map[string]string{
				"packer.io/acceptance-test": "true",
			}); err != nil {
				return err
			}
			if err := kubevirttest.CheckLabels(dataSource, map[string]string{
				"instancetype.kubevirt.io/default-instancetype": instanceType,
				"instancetype.kubevirt.io/default-preference":   preference,
				"packer.io/acceptance-test":                     "true",
			}); err != nil {
				return err
			}
			if err := kubevirttest.CheckTemporaryVM(client, namespace, cloneName); err != nil {
				return err
			}
			if err := kubevirttest.CheckMediaConfigMap(client, namespace, cloneName); err != nil {
				return err
			}
			return nil
		},
	}
	acctest.TestPlugin(t, testCase)
}

func TestAccCloneBuilder_Fedora(t *testing.T) {
	namespace := kubevirttest.RandomNamespace(testFedoraNamespacePrefix)
	runCloneAccTest(t,
		"kubevirt_clone_fedora",
		namespace,
		testCloneTemplate(testFedoraCloneName, namespace, testFedoraSourceDVName, testDiskSize, testFedoraCloneInstance, testFedoraClonePreference, testFedoraCloneSSHUser, testFedoraCloneSSHPass, "portforward", "", ""),
		testFedoraSourceDVName, testFedoraSourceImage, testFedoraSourceDVSize,
		testFedoraCloneName, testFedoraCloneInstance, testFedoraClonePreference,
	)
}

// TestAccCloneBuilder_FedoraVSOCK connects the communicator over VSOCK to a
// guest without network. Fedora 45 accepts SSH on VSOCK port 22 through
// systemd-ssh-generator.
func TestAccCloneBuilder_FedoraVSOCK(t *testing.T) {
	// vsockUserData turns the guest network off at every boot, so that the VM is
	// only reachable over VSOCK: a port forward has no guest address to reach.
	const vsockUserData = `
      bootcmd:
        - nmcli networking off`

	// vsockInline fails the build if the guest still has an IPv4 address, which
	// would let the communicator connect without VSOCK.
	const vsockInline = `
      "if ip -4 addr show scope global | grep -q inet; then echo 'The guest has an IPv4 address: VSOCK is not the only way in'; exit 1; fi",
      "echo 'The guest has no IPv4 address: the communicator connected over VSOCK'",`

	namespace := kubevirttest.RandomNamespace(testFedoraVSOCKNamespacePrefix)
	runCloneAccTest(t,
		"kubevirt_clone_fedora_vsock",
		namespace,
		testCloneTemplate(testFedoraVSOCKCloneName, namespace, testFedoraSourceDVName, testDiskSize, testFedoraCloneInstance, testFedoraClonePreference, testFedoraCloneSSHUser, testFedoraCloneSSHPass, "vsock", vsockUserData, vsockInline),
		testFedoraSourceDVName, testFedoraSourceImage, testFedoraSourceDVSize,
		testFedoraVSOCKCloneName, testFedoraCloneInstance, testFedoraClonePreference,
	)
}

func TestAccCloneBuilder_Ubuntu(t *testing.T) {
	namespace := kubevirttest.RandomNamespace(testUbuntuNamespacePrefix)
	runCloneAccTest(t,
		"kubevirt_clone_ubuntu",
		namespace,
		testCloneTemplate(testUbuntuCloneName, namespace, testUbuntuSourceDVName, testDiskSize, testUbuntuCloneInstance, testUbuntuClonePreference, testUbuntuCloneSSHUser, testUbuntuCloneSSHPass, "portforward", "", ""),
		testUbuntuSourceDVName, testUbuntuSourceImage, testUbuntuSourceDVSize,
		testUbuntuCloneName, testUbuntuCloneInstance, testUbuntuClonePreference,
	)
}
