// SPDX-FileCopyrightText: 2023 The Keptn Project
// SPDX-License-Identifier: Apache-2.0

package handlers

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetImageVersionRegistryPortAndDigest(t *testing.T) {
	version, err := getImageVersion("localhost:5000/myimage:v1.2.3")
	require.NoError(t, err)
	require.Equal(t, "v1.2.3", version)

	version, err = getImageVersion("localhost:5000/myimage:v1.2.3@sha256:abc123")
	require.NoError(t, err)
	require.Equal(t, "v1.2.3", version)

	for _, image := range []string{"localhost:5000/myimage", "myimage@sha256:abc123", "localhost:5000/myimage:latest", "myimage"} {
		_, err := getImageVersion(image)
		require.Error(t, err, image)
	}
}
