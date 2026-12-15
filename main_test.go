// Copyright (c) 2024 VEXXHOST, Inc.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"libvirt.org/go/libvirt"
)

func TestReloadVNCReleasesDomains(t *testing.T) {
	for _, tc := range []struct {
		name     string
		response string
		err      error
		guests   int
	}{
		{"no guests", "", nil, 0},
		{"success", `{"return":{}}`, nil, 2},
		{"transport error", "", errors.New("monitor unavailable"), 2},
		{"QMP error", `{"error":{"class":"GenericError","desc":"reload failed"}}`, nil, 2},
		{"invalid JSON", "not-json", nil, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for cycle := range 5 {
				conn, err := libvirt.NewConnect("test:///default")
				require.NoError(t, err)

				// The test driver starts with one running guest named test.
				if tc.guests == 0 {
					domain, err := conn.LookupDomainByName("test")
					require.NoError(t, err)
					require.NoError(t, domain.Destroy())
					require.NoError(t, domain.Free())
				} else {
					domain, err := conn.DomainCreateXML(`<domain type="test"><name>second</name><memory>65536</memory><os><type>hvm</type></os></domain>`, 0)
					require.NoError(t, err)
					require.NoError(t, domain.Free())
				}

				calls := 0
				reloadVNC(conn, func(*libvirt.Domain) (string, error) {
					calls++
					return tc.response, tc.err
				})
				remaining, err := conn.Close()
				require.NoError(t, err)
				require.Equal(t, tc.guests, calls)
				require.Zero(t, remaining, "connection still referenced after cycle %d", cycle)
			}
		})
	}
}

func TestValidateQMPResponse(t *testing.T) {
	err := validateQMPResponse(`{"return":{},"id":"libvirt-1"}`)
	require.NoError(t, err)
}

func TestValidateQMPResponseWithQMPError(t *testing.T) {
	err := validateQMPResponse(`{"id":"libvirt-1","error":{"class":"GenericError","desc":"Unable to access credentials /etc/pki/libvirt-vnc/ca-cert.pem: No such file or directory"}}`)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "GenericError")
	assert.Contains(t, err.Error(), "Unable to access credentials")
}

func TestValidateQMPResponseWithInvalidJSON(t *testing.T) {
	err := validateQMPResponse(`not-json`)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse qmp response")
}
