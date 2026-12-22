// Copyright (c) Red Hat, Inc.
// SPDX-License-Identifier: MPL-2.0

package iso_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	clientfeatures "k8s.io/client-go/features"
	clientfeaturestesting "k8s.io/client-go/features/testing"
)

func TestIso(t *testing.T) {
	// The fake clientset does not implement the streaming watch-list protocol
	// (initial events plus a bookmark), so UntilWithSync would stall until the
	// timeout when WatchListClient is enabled. Use the classic list-then-watch
	// path in the unit tests.
	clientfeaturestesting.SetFeatureDuringTest(t, clientfeatures.WatchListClient, false)

	RegisterFailHandler(Fail)
	RunSpecs(t, "ISO Builder Suite")
}
