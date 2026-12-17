// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of Cilium

package httpserverdefaults

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestHTTPServerDefaults(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), Analyzer, "server")
}
