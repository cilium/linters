// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of Cilium

// Package httpserverdefaults defines an Analyzer that checks net/http.Server literals
// for explicit read header, write, and idle timeouts, and a maximum header size.
package httpserverdefaults
