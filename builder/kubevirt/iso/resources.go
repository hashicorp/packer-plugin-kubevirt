// Copyright (c) Red Hat, Inc.
// SPDX-License-Identifier: MPL-2.0

package iso

import (
	"github.com/hashicorp/packer-plugin-kubevirt/builder/kubevirt/common"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ptr "k8s.io/utils/ptr"

	v1 "kubevirt.io/api/core/v1"
	instancetypeapi "kubevirt.io/api/instancetype"
	cdiv1 "kubevirt.io/containerized-data-importer-api/pkg/apis/core/v1beta1"
)

func virtualMachine(
	name,
	rootDiskName,
	namespace,
	isoVolumeName,
	diskSize,
	instanceType,
	preferenceName,
	instanceTypeKind,
	preferenceKind,
	osType,
	diskBus,
	mediaLabel,
	virtioContainerImage string,
	networks []Network,
	storage common.StorageConfig,
	runStrategy v1.VirtualMachineRunStrategy,
	autoattachVSOCK bool) *v1.VirtualMachine {
	var disks []v1.Disk
	var volumes []v1.Volume

	vmNetworks := make([]v1.Network, len(networks))
	vmInterfaces := make([]v1.Interface, len(networks))

	if instanceTypeKind == "" {
		instanceTypeKind = instancetypeapi.ClusterSingularResourceName
	}

	if preferenceKind == "" {
		preferenceKind = instancetypeapi.ClusterSingularPreferenceResourceName
	}

	if osType == "linux" {
		disks = getLinuxVirtualMachineDisks(diskBus)
		volumes = getLinuxVirtualMachineVolumes(rootDiskName, name, isoVolumeName, mediaLabel)
	}

	if osType == "windows" {
		disks = getWindowsVirtualMachineDisks()
		volumes = getWindowsVirtualMachineVolumes(rootDiskName, name, isoVolumeName, virtioContainerImage)
	}

	for i, n := range networks {
		vmNetworks[i], vmInterfaces[i] = convertToNetwork(n)
	}

	return &v1.VirtualMachine{
		TypeMeta: metav1.TypeMeta{
			APIVersion: v1.GroupVersion.String(),
			Kind:       "VirtualMachine",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
		},
		Spec: v1.VirtualMachineSpec{
			RunStrategy: ptr.To(runStrategy),
			Instancetype: &v1.InstancetypeMatcher{
				Kind: instanceTypeKind,
				Name: instanceType,
			},
			Preference: &v1.PreferenceMatcher{
				Kind: preferenceKind,
				Name: preferenceName,
			},
			DataVolumeTemplates: []v1.DataVolumeTemplateSpec{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name: rootDiskName,
					},
					Spec: cdiv1.DataVolumeSpec{
						PVC: common.PersistentVolumeClaimSpec(diskSize, storage.StorageClassName, storage.AccessMode, storage.VolumeMode),
						Source: &cdiv1.DataVolumeSource{
							Blank: &cdiv1.DataVolumeBlankImage{},
						},
					},
				},
			},
			Template: &v1.VirtualMachineInstanceTemplateSpec{
				Spec: v1.VirtualMachineInstanceSpec{
					Networks: vmNetworks,
					Domain: v1.DomainSpec{
						Devices: v1.Devices{
							Interfaces:      vmInterfaces,
							AutoattachVSOCK: new(autoattachVSOCK),
							Disks:           disks,
						},
					},
					Volumes: volumes,
				},
			},
		},
	}
}

func getLinuxVirtualMachineDisks(diskBus string) []v1.Disk {
	rootdisk := uint(1)
	cdrom := uint(2)
	oemdrv := uint(3)

	return []v1.Disk{
		{
			Name: "cdrom",
			DiskDevice: v1.DiskDevice{
				CDRom: &v1.CDRomTarget{
					Bus:  v1.DiskBus(diskBus),
					Tray: "closed",
				},
			},
			BootOrder: &cdrom,
		},
		{
			Name: "oemdrv",
			DiskDevice: v1.DiskDevice{
				CDRom: &v1.CDRomTarget{
					Bus:  v1.DiskBus(diskBus),
					Tray: "closed",
				},
			},
			BootOrder: &oemdrv,
		},
		{
			Name: "rootdisk",
			DiskDevice: v1.DiskDevice{
				Disk: &v1.DiskTarget{},
			},
			BootOrder: &rootdisk,
		},
	}
}

func getLinuxVirtualMachineVolumes(rootDiskName, name, isoVolumeName, mediaLabel string) []v1.Volume {
	if mediaLabel == "" {
		mediaLabel = common.DefaultMediaLabel
	}

	return []v1.Volume{
		{
			Name: "cdrom",
			VolumeSource: v1.VolumeSource{
				DataVolume: &v1.DataVolumeSource{
					Name: isoVolumeName,
				},
			},
		},
		{
			Name: "rootdisk",
			VolumeSource: v1.VolumeSource{
				DataVolume: &v1.DataVolumeSource{
					Name: rootDiskName,
				},
			},
		},
		{
			Name: "oemdrv",
			VolumeSource: v1.VolumeSource{
				ConfigMap: &v1.ConfigMapVolumeSource{
					LocalObjectReference: corev1.LocalObjectReference{
						Name: name,
					},
					VolumeLabel: mediaLabel,
				},
			},
		},
	}
}

func getWindowsVirtualMachineDisks() []v1.Disk {
	rootdisk := uint(1)
	cdrom := uint(2)

	return []v1.Disk{
		{
			Name: "cdrom",
			DiskDevice: v1.DiskDevice{
				CDRom: &v1.CDRomTarget{
					Bus: "sata",
				},
			},
			BootOrder: &cdrom,
		},
		{
			Name: "rootdisk",
			DiskDevice: v1.DiskDevice{
				Disk: &v1.DiskTarget{},
			},
			BootOrder: &rootdisk,
		},
		{
			Name: "virtiocontainerdisk",
			DiskDevice: v1.DiskDevice{
				CDRom: &v1.CDRomTarget{
					Bus: "sata",
				},
			},
		},
		{
			Name: "sysprep",
			DiskDevice: v1.DiskDevice{
				CDRom: &v1.CDRomTarget{
					Bus: "sata",
				},
			},
		},
	}
}

func getWindowsVirtualMachineVolumes(rootDiskName, name, isoVolumeName, virtioContainerImage string) []v1.Volume {
	if virtioContainerImage == "" {
		virtioContainerImage = DefaultVirtIOContainerImage
	}

	return []v1.Volume{
		{
			Name: "cdrom",
			VolumeSource: v1.VolumeSource{
				DataVolume: &v1.DataVolumeSource{
					Name: isoVolumeName,
				},
			},
		},
		{
			Name: "rootdisk",
			VolumeSource: v1.VolumeSource{
				DataVolume: &v1.DataVolumeSource{
					Name: rootDiskName,
				},
			},
		},
		{
			Name: "sysprep",
			VolumeSource: v1.VolumeSource{
				Sysprep: &v1.SysprepSource{
					ConfigMap: &corev1.LocalObjectReference{
						Name: name,
					},
				},
			},
		},
		{
			Name: "virtiocontainerdisk",
			VolumeSource: v1.VolumeSource{
				ContainerDisk: &v1.ContainerDiskSource{
					Image: virtioContainerImage,
				},
			},
		},
	}
}

func convertToNetwork(n Network) (v1.Network, v1.Interface) {
	vmNetwork := v1.Network{Name: n.Name}
	vmInterface := v1.Interface{Name: n.Name}

	switch {
	case n.Pod != nil:
		// Pod network, and masquerade interface.
		vmNetwork.NetworkSource.Pod = &v1.PodNetwork{
			VMNetworkCIDR:     n.Pod.VMNetworkCIDR,
			VMIPv6NetworkCIDR: n.Pod.VMIPv6NetworkCIDR,
		}
		vmInterface.InterfaceBindingMethod.Masquerade = &v1.InterfaceMasquerade{}
	case n.Multus != nil:
		// Multus network, and bridge interface.
		vmNetwork.NetworkSource.Multus = &v1.MultusNetwork{
			NetworkName: n.Multus.NetworkName,
			Default:     n.Multus.Default,
		}
		vmInterface.InterfaceBindingMethod.Bridge = &v1.InterfaceBridge{}
	default:
		// No source specified: fall back to the pod network, as documented
		// for NetworkSource. KubeVirt rejects networks without a type.
		vmNetwork.NetworkSource.Pod = &v1.PodNetwork{}
		vmInterface.InterfaceBindingMethod.Masquerade = &v1.InterfaceMasquerade{}
	}
	return vmNetwork, vmInterface
}
