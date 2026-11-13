// Copyright (c) Red Hat, Inc.
// SPDX-License-Identifier: MPL-2.0

package iso_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/golang/mock/gomock"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	kubevirtcommon "github.com/hashicorp/packer-plugin-kubevirt/builder/kubevirt/common"
	"github.com/hashicorp/packer-plugin-kubevirt/builder/kubevirt/iso"
	"github.com/hashicorp/packer-plugin-sdk/communicator"
	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/watch"
	k8stesting "k8s.io/client-go/testing"

	v1 "kubevirt.io/api/core/v1"
	"kubevirt.io/client-go/kubecli"
	kubevirtfake "kubevirt.io/client-go/kubevirt/fake"
)

var _ = Describe("StepWaitForVMShutdown", func() {
	const (
		namespace = "test-ns"
		name      = "test-vm"
	)

	var (
		virtClient *kubevirtfake.Clientset
		vmiWatch   *watch.FakeWatcher
		client     kubecli.KubevirtClient
		state      *multistep.BasicStateBag
	)

	newStep := func(commType string, timeout time.Duration) *iso.StepWaitForVMShutdown {
		return &iso.StepWaitForVMShutdown{
			Config: iso.Config{
				BuilderConfig: kubevirtcommon.BuilderConfig{
					Name:      name,
					Namespace: namespace,
					Comm:      communicator.Config{Type: commType},
				},
				InstallationWaitTimeout: timeout,
			},
			Client: client,
		}
	}

	vmi := func(uid types.UID, phase v1.VirtualMachineInstancePhase) *v1.VirtualMachineInstance {
		return &v1.VirtualMachineInstance{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace, UID: uid},
			Status:     v1.VirtualMachineInstanceStatus{Phase: phase},
		}
	}

	// setup lists the given VMIs, then delivers the events sent to vmiWatch.
	setup := func(objects ...runtime.Object) {
		virtClient = kubevirtfake.NewSimpleClientset(objects...)
		vmiWatch = watch.NewFakeWithChanSize(10, false)
		virtClient.PrependWatchReactor("virtualmachineinstances", k8stesting.DefaultWatchReactor(vmiWatch, nil))

		mock := kubecli.NewMockKubevirtClient(gomock.NewController(GinkgoT()))
		mock.EXPECT().VirtualMachineInstance(gomock.Any()).DoAndReturn(func(ns string) kubecli.VirtualMachineInstanceInterface {
			return virtClient.KubevirtV1().VirtualMachineInstances(ns)
		}).AnyTimes()
		client = mock
	}

	BeforeEach(func() {
		state = new(multistep.BasicStateBag)
		state.Put("ui", &packer.BasicUi{
			Reader:      strings.NewReader(""),
			Writer:      io.Discard,
			ErrorWriter: io.Discard,
		})
		setup()
	})

	DescribeTable("continues without waiting when a communicator is configured",
		func(commType string) {
			step := newStep(commType, 5*time.Minute)
			Expect(step.Run(context.Background(), state)).To(Equal(multistep.ActionContinue))
			Expect(virtClient.Actions()).To(BeEmpty())
		},
		Entry("ssh", "ssh"),
		Entry("winrm", "winrm"),
	)

	Context("without a communicator", func() {
		It("halts when no timeout is set", func() {
			Expect(newStep("none", 0).Run(context.Background(), state)).To(Equal(multistep.ActionHalt))
			Expect(state.Get("error")).To(MatchError(ContainSubstring("installation_wait_timeout must be set")))
		})

		It("continues when the VMI already succeeded", func() {
			setup(vmi("1", v1.Succeeded))
			Expect(newStep("none", 10*time.Second).Run(context.Background(), state)).To(Equal(multistep.ActionContinue))
		})

		It("continues when the guest powers off", func() {
			setup(vmi("1", v1.Running))
			vmiWatch.Modify(vmi("1", v1.Succeeded))

			Expect(newStep("none", 10*time.Second).Run(context.Background(), state)).To(Equal(multistep.ActionContinue))
		})

		It("continues when the Succeeded VMI is only seen being deleted", func() {
			setup(vmi("1", v1.Running))
			vmiWatch.Delete(vmi("1", v1.Succeeded))

			Expect(newStep("none", 10*time.Second).Run(context.Background(), state)).To(Equal(multistep.ActionContinue))
		})

		It("keeps waiting while KubeVirt restarts a failed guest", func() {
			setup(vmi("1", v1.Running))
			vmiWatch.Modify(vmi("1", v1.Failed))
			vmiWatch.Delete(vmi("1", v1.Failed))
			vmiWatch.Add(vmi("2", v1.Running))
			vmiWatch.Modify(vmi("2", v1.Succeeded))

			Expect(newStep("none", 10*time.Second).Run(context.Background(), state)).To(Equal(multistep.ActionContinue))
		})

		DescribeTable("halts when the VM does not power off within the timeout",
			func(events func()) {
				setup(vmi("1", v1.Running))
				events()

				Expect(newStep("none", 2*time.Second).Run(context.Background(), state)).To(Equal(multistep.ActionHalt))
				Expect(state.Get("error")).To(MatchError(ContainSubstring("did not shut down within installation_wait_timeout")))
			},
			Entry("while the installation runs", func() {}),
			Entry("after the guest failed and was restarted", func() {
				vmiWatch.Modify(vmi("1", v1.Failed))
				vmiWatch.Delete(vmi("1", v1.Failed))
				vmiWatch.Add(vmi("2", v1.Running))
			}),
		)

		It("halts when the VMI cannot be read", func() {
			setup(vmi("1", v1.Running))
			virtClient.PrependReactor("get", "virtualmachineinstances", func(k8stesting.Action) (bool, runtime.Object, error) {
				return true, nil, errors.New("connection refused")
			})

			Expect(newStep("none", 10*time.Second).Run(context.Background(), state)).To(Equal(multistep.ActionHalt))
			Expect(state.Get("error")).To(MatchError(ContainSubstring("connection refused")))
		})

		It("halts without an error when the build is cancelled", func() {
			setup(vmi("1", v1.Running))
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()

			Expect(newStep("none", 30*time.Second).Run(ctx, state)).To(Equal(multistep.ActionHalt))
			_, hasError := state.GetOk("error")
			Expect(hasError).To(BeFalse())
		})
	})
})
