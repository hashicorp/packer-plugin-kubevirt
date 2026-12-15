// Copyright (c) Red Hat, Inc.
// SPDX-License-Identifier: MPL-2.0

package common

import (
	"fmt"
	"math"

	v1 "kubevirt.io/api/core/v1"
	"kubevirt.io/client-go/kubecli"
	kvcorev1 "kubevirt.io/client-go/kubevirt/typed/core/v1"
)

// vsockResource adapts the VSOCK subresource of a VirtualMachineInstance to
// PortforwardableResource, so the PortForwarder can tunnel over VSOCK without
// changes. It follows virtctl's `port-forward --vsock`.
type vsockResource struct {
	vmis kubecli.VirtualMachineInstanceInterface
}

// NewVSOCKResource returns a PortforwardableResource that opens VSOCK
// connections to the VirtualMachineInstances of the given client.
func NewVSOCKResource(vmis kubecli.VirtualMachineInstanceInterface) PortforwardableResource {
	return vsockResource{vmis: vmis}
}

func (v vsockResource) PortForward(name string, port int, protocol string) (kvcorev1.StreamInterface, error) {
	if protocol != ProtocolTCP {
		return nil, fmt.Errorf("forwarding protocol %q is not supported over VSOCK, only %q is", protocol, ProtocolTCP)
	}
	if port <= 0 || port > math.MaxUint32 {
		return nil, fmt.Errorf("invalid VSOCK port %d, must be between 1 and %d", port, uint32(math.MaxUint32))
	}

	// TLS stays off: with TLS, virt-handler expects the guest service to
	// complete KubeVirt's TLS handshake, which sshd cannot do. SSH encrypts the
	// traffic end to end anyway.
	return v.vmis.VSOCK(name, &v1.VSOCKOptions{
		TargetPort: uint32(port), //nolint:gosec // bounds-checked above
		UseTLS:     new(false),
	})
}
