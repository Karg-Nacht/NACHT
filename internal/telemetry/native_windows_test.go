// SPDX-License-Identifier: GPL-3.0-only

package telemetry

import (
	"reflect"
	"testing"
	"unicode/utf16"
)

func TestVolumeMountMultiString(t *testing.T) {
	values := utf16.Encode([]rune("C:\\\x00C:\\mounts\\data\\\x00D:\\\x00\x00ignored"))
	want := []string{`C:\`, `C:\mounts\data\`, `D:\`}
	if got := multiString(values); !reflect.DeepEqual(got, want) {
		t.Fatalf("paths=%q want=%q", got, want)
	}
}
