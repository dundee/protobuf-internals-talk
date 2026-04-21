package main

import (
	"fmt"

	"google.golang.org/protobuf/proto"
)

func main() {
	msg := &Test{
		Id: 5,
	}
	out, err := proto.Marshal(msg)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Serialized: % x\n", out)
}
