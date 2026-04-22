package main

import (
	"fmt"

	"google.golang.org/protobuf/encoding/protowire"
)

func main() {
	data := []byte{0x08, 0x05, 0x12, 0x03, 0x47, 0x6f, 0x21, 0x1a, 0x03, 0x01, 0x02, 0x03}

	for len(data) > 0 {
		fieldNumber, wireType, n := protowire.ConsumeTag(data)
		if n < 0 {
			panic("Failed to consume tag")
		}

		m := 0
		var length uint64
		if wireType == 2 { // Length-delimited
			length, m = protowire.ConsumeVarint(data[n:])
			if m < 0 {
				panic("Failed to consume length")
			}
			fmt.Printf("Field Number: %d, Wire Type: %d, Length: %d, Value HEX: % x, Value STRING: %s\n", fieldNumber, wireType, length, data[n+m:n+m+int(length)], string(data[n+m:n+m+int(length)]))
		} else {
			m = protowire.ConsumeFieldValue(fieldNumber, wireType, data[n:])
			if m < 0 {
				panic("Failed to consume field value")
			}
			fmt.Printf("Field Number: %d, Wire Type: %d, Value HEX: % x, Value STRING: %s\n", fieldNumber, wireType, data[n:n+m], string(data[n:n+m]))
		}

		data = data[n+m+int(length):]
	}
}
