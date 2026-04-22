package main

import (
	"encoding/json"
	"testing"

	"google.golang.org/protobuf/proto"
)

func TestMarshall(t *testing.T) {
	msg := &Test{
		Id:   5,
		Name: "test",
		Nums: []int32{1, 2, 3},
	}
	data, err := proto.Marshal(msg)
	if err != nil {
		t.Fatalf("Failed to marshal: %v", err)
	}
	if len(data) != 13 {
		t.Fatalf("Expected length 13, got %d", len(data))
	}
}

func TestMarshalJSON(t *testing.T) {
	msg := &Test{
		Id:   5,
		Name: "test",
		Nums: []int32{1, 2, 3},
	}
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("Failed to marshal JSON: %v", err)
	}
	if len(data) != 37 {
		t.Fatalf("Expected length 37, got %d", len(data))
	}
}

func BenchmarkMarshal(b *testing.B) {
	msg := &Test{
		Id:   5,
		Name: "test",
		Nums: []int32{1, 2, 3},
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := proto.Marshal(msg)
		if err != nil {
			panic(err)
		}
	}
}

func BenchmarkJSONMarshal(b *testing.B) {
	msg := &Test{
		Id:   5,
		Name: "test",
		Nums: []int32{1, 2, 3},
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := json.Marshal(msg)
		if err != nil {
			panic(err)
		}
	}
}

func BenchmarkUnmarshal(b *testing.B) {
	msg := &Test{
		Id:   5,
		Name: "test",
		Nums: []int32{1, 2, 3},
	}
	data, err := proto.Marshal(msg)
	if err != nil {
		panic(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var m Test
		err := proto.Unmarshal(data, &m)
		if err != nil {
			panic(err)
		}
	}
}

func BenchmarkJSONUnmarshal(b *testing.B) {
	msg := &Test{
		Id:   5,
		Name: "test",
		Nums: []int32{1, 2, 3},
	}
	data, err := json.Marshal(msg)
	if err != nil {
		panic(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var m Test
		err := json.Unmarshal(data, &m)
		if err != nil {
			panic(err)
		}
	}
}
