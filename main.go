package main

import (
	"fmt"

	"google.golang.org/protobuf/proto"
)

func main() {
	msg := &Test{
		Id:   5,
		Name: "test",
		Nums: []int32{1, 2, 3},
	}
	out, err := proto.Marshal(msg)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Serialized: % x\n", out)
}
