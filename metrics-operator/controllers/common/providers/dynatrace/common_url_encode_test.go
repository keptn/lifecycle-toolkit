// SPDX-FileCopyrightText: 2023 The Keptn Project
// SPDX-License-Identifier: Apache-2.0

package dynatrace

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestURLencodeQueryPreservesEqualsInValues(t *testing.T) {
	require.Equal(t, "filter=a%3Db&flag&name=hello+world", urlEncodeQuery("filter=a=b&flag&name=hello world"))
	require.Equal(t, "token=abc%3D%3D", urlEncodeQuery("token=abc=="))
	require.Equal(t, "", urlEncodeQuery(""))
}
