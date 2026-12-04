// Copyright (c) Red Hat, Inc.
// SPDX-License-Identifier: MPL-2.0

package iso

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hashicorp/packer-plugin-kubevirt/builder/kubevirt/common"
	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/tools/cache"
	watchtools "k8s.io/client-go/tools/watch"

	v1 "kubevirt.io/api/core/v1"
	"kubevirt.io/client-go/kubecli"
)

type StepWaitForVMShutdown struct {
	Config Config
	Client kubecli.KubevirtClient
}

func (s *StepWaitForVMShutdown) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := state.Get("ui").(packer.Ui)

	// When a communicator is configured, it handles readiness detection
	// through its own retry loop - no need to wait here.
	if s.Config.Comm.Type != "none" {
		return multistep.ActionContinue
	}

	timeout := s.Config.InstallationWaitTimeout
	if timeout <= 0 {
		return common.Halt(state, fmt.Errorf("installation_wait_timeout must be set when no communicator is configured"))
	}

	ui.Sayf("Waiting for the VirtualMachine (%s/%s) to shut down at the end of the installation (timeout: %s)...",
		s.Config.Namespace, s.Config.Name, timeout)

	err := s.waitForShutdown(ctx, timeout)
	switch {
	case err == nil:
		ui.Say("The VirtualMachine shut down, the installation is complete.")
		return multistep.ActionContinue
	case ctx.Err() != nil:
		return multistep.ActionHalt
	case errors.Is(err, context.DeadlineExceeded):
		return common.Halt(state, fmt.Errorf("the VirtualMachine (%s/%s) did not shut down within installation_wait_timeout (%s): "+
			"the installation must power off the VM when it completes", s.Config.Namespace, s.Config.Name, timeout))
	default:
		return common.Halt(state, fmt.Errorf("error while waiting for the installation to complete: %w", err))
	}
}

// waitForShutdown watches the VMI until the guest powers off cleanly, which
// leaves it Succeeded. KubeVirt deletes a Succeeded VMI a few seconds later so
// every event is checked, deletions included.  With the RerunOnFailure run
// strategy, a guest that fails is restarted in a
// new VMI, so a Failed VMI is not the end of the installation.
func (s *StepWaitForVMShutdown) waitForShutdown(ctx context.Context, timeout time.Duration) error {
	name := s.Config.Name
	namespace := s.Config.Namespace
	vmis := s.Client.VirtualMachineInstance(namespace)

	// The UntilWithSync with a listWatch creates an informer that retries
	// failed requests, so report errors such as missing permissions now rather
	// than when the timeout expires.
	if _, err := vmis.Get(ctx, name, metav1.GetOptions{}); err != nil && !apierrors.IsNotFound(err) {
		return fmt.Errorf("failed to get the VirtualMachineInstance (%s/%s): %w", namespace, name, err)
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	fieldSelector := fields.OneTermEqualSelector("metadata.name", name).String()
	lw := &cache.ListWatch{
		ListFunc: func(options metav1.ListOptions) (runtime.Object, error) {
			options.FieldSelector = fieldSelector
			return vmis.List(timeoutCtx, options)
		},
		WatchFunc: func(options metav1.ListOptions) (watch.Interface, error) {
			options.FieldSelector = fieldSelector
			return vmis.Watch(timeoutCtx, options)
		},
	}

	_, err := watchtools.UntilWithSync(timeoutCtx, lw, &v1.VirtualMachineInstance{}, nil, func(event watch.Event) (bool, error) {
		vmi, ok := event.Object.(*v1.VirtualMachineInstance)
		return ok && vmi.Status.Phase == v1.Succeeded, nil
	})
	if err != nil && timeoutCtx.Err() != nil {
		return timeoutCtx.Err()
	}
	return err
}

func (s *StepWaitForVMShutdown) Cleanup(multistep.StateBag) {
	// Left blank intentionally
}
