// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of Cilium

package server

import (
	"net/http"
	"time"
)

const zeroTimeout = time.Second - time.Second

type serverAlias = http.Server

type Server struct {
	Addr string
}

var (
	_ = &http.Server{} // want `^http\.Server literal is missing or has zero values for required fields: ReadHeaderTimeout, WriteTimeout, IdleTimeout, MaxHeaderBytes$`

	_ = http.Server{ // want `^http\.Server literal is missing or has zero values for required fields: IdleTimeout, MaxHeaderBytes$`
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      60 * time.Second,
	}

	_ = serverAlias{ // want `^http\.Server literal is missing or has zero values for required fields: ReadHeaderTimeout, MaxHeaderBytes$`
		ReadHeaderTimeout: zeroTimeout,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    0,
	}

	_ = http.Server{ // want `^http\.Server literal is missing or has zero value for required field: ReadHeaderTimeout$`
		ReadHeaderTimeout: zeroTimeout,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}

	_ = []*http.Server{
		{}, // want `^http\.Server literal is missing or has zero values for required fields: ReadHeaderTimeout, WriteTimeout, IdleTimeout, MaxHeaderBytes$`
	}

	_ = &http.Server{
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}

	_ = Server{Addr: ":8080"}
)
