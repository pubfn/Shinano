package zero_proto

import (
	"log"

	"Shinano/protobuf"

	"google.golang.org/protobuf/proto"
)

func Build_11402(msg *[]byte) ([]byte, int) {
	sc_11402 := &protobuf.SC_11402{
		Result: proto.Uint32(0),
		RoomId: proto.Uint32(0),
	}

	data, err := proto.Marshal(sc_11402)
	if err != nil {
		log.Fatal(err)
	}

	return data, 11402
}
