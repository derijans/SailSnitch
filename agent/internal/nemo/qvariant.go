// SPDX-License-Identifier: GPL-3.0-or-later

package nemo

import (
	"encoding/base64"
	"encoding/binary"
	"strings"
	"unicode/utf16"
)

const (
	qMetaTypeQString = 10
	qVariantNotNull  = 0
)

// remoteAction formats an x-nemo-remote-action hint value. Lipstick reads
// each argument as a base64 encoded QDataStream of a QVariant.
func remoteAction(target ActionTarget, method string, arguments ...string) string {
	fields := []string{target.Service, target.Path, target.Interface, method}
	for _, argument := range arguments {
		fields = append(fields, base64.StdEncoding.EncodeToString(stringVariant(argument)))
	}
	return strings.Join(fields, " ")
}

func stringVariant(value string) []byte {
	utf16Units := utf16.Encode([]rune(value))
	encoded := binary.BigEndian.AppendUint32(nil, qMetaTypeQString)
	encoded = append(encoded, qVariantNotNull)
	encoded = binary.BigEndian.AppendUint32(encoded, uint32(2*len(utf16Units)))
	for _, unit := range utf16Units {
		encoded = binary.BigEndian.AppendUint16(encoded, unit)
	}
	return encoded
}
