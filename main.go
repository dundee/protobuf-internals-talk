package main

import (
	"fmt"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
)

func main() {
	data := []byte{0x08, 0x05, 0x12, 0x03, 0x47, 0x6f, 0x21, 0x1a, 0x03, 0x01, 0x02, 0x03}

	for i := 0; i < len(data); {

		fmt.Printf("index: %d\n", i)

		fieldNumber, wireType := consumeTag(data[i])

		fmt.Printf("Field Number: %d, Wire Type: %d\n", fieldNumber, wireType)

		i++

		switch wireType {
		case 0:
			fmt.Printf("Varint: %d\n", data[i])
			i++
		case 2:
			length := int(data[i])
			fmt.Printf("Length-delimited: %d bytes\n", length)
			fmt.Printf("Data: % x, as string: %s\n", data[i+1:i+1+length], string(data[i+1:i+1+length]))
			i += length + 1
		default:
			panic(fmt.Sprintf("Unsupported wire type: %d", wireType))
		}
	}

	// validate
	msg := &Test{
		Id:   5,
		Name: "Go!",
		Nums: []int32{1, 2, 3},
	}
	out, err := proto.Marshal(msg)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Serialized: % x\n", out)
	fmt.Printf("Equals: %v\n", cmp.Equal(out, data))
}

func consumeTag(b byte) (fieldNumber int, wireType int) {
	if b&0x80 != 0 {
		panic("Continuation bit is set, this is not implemented yet")
	}

	fieldNumber = int(b >> 3)
	wireType = int(b & 0x7)
	return fieldNumber, wireType
}
