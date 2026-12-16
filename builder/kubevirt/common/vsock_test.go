// Copyright (c) Red Hat, Inc.
// SPDX-License-Identifier: MPL-2.0

package common_test

import (
	"errors"
	"net"

	"github.com/golang/mock/gomock"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/hashicorp/packer-plugin-kubevirt/builder/kubevirt/common"

	v1 "kubevirt.io/api/core/v1"
	kubecli "kubevirt.io/client-go/kubecli"
	kvcorev1 "kubevirt.io/client-go/kubevirt/typed/core/v1"
)

// stubStream is a StreamInterface the adapter only passes through.
type stubStream struct{}

func (stubStream) Stream(kvcorev1.StreamOptions) error { return nil }
func (stubStream) AsConn() net.Conn                    { return nil }

var _ = Describe("VSOCK resource", func() {
	const name = "test-vm"

	var mockVMI *kubecli.MockVirtualMachineInstanceInterface

	BeforeEach(func() {
		// The controller registers Finish with GinkgoT().Cleanup.
		mockVMI = kubecli.NewMockVirtualMachineInstanceInterface(gomock.NewController(GinkgoT()))
	})

	It("opens a VSOCK stream to the target port without TLS", func() {
		stream := &stubStream{}
		mockVMI.EXPECT().
			VSOCK(name, &v1.VSOCKOptions{TargetPort: 22, UseTLS: new(false)}).
			Return(stream, nil)

		got, err := common.NewVSOCKResource(mockVMI).PortForward(name, 22, common.ProtocolTCP)
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(BeIdenticalTo(stream))
	})

	It("returns VSOCK errors", func() {
		mockVMI.EXPECT().
			VSOCK(name, gomock.Any()).
			Return(nil, errors.New("Websocket failed with http status: 403 Forbidden"))

		_, err := common.NewVSOCKResource(mockVMI).PortForward(name, 22, common.ProtocolTCP)
		Expect(err).To(MatchError(ContainSubstring("403 Forbidden")))
	})

	DescribeTable("rejects invalid requests without calling the API",
		func(port int, protocol, msg string) {
			_, err := common.NewVSOCKResource(mockVMI).PortForward(name, port, protocol)
			Expect(err).To(MatchError(ContainSubstring(msg)))
		},
		Entry("UDP", 22, "udp", `protocol "udp" is not supported`),
		Entry("port 0", 0, common.ProtocolTCP, "invalid VSOCK port 0"),
		Entry("negative port", -1, common.ProtocolTCP, "invalid VSOCK port -1"),
	)
})
