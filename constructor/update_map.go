package constructor

import (
	"fmt"
	"log"

	"Shinano/protobuf"

	"google.golang.org/protobuf/proto"
)

func (b *Builder) Build_13105(msg *[]byte) ([]byte, int) {
	mapUpdate := b.Chapter.MapUpdate()

	fmt.Println(mapUpdate)
	sc := &protobuf.SC_13105{
		MapUpdate:    mapUpdate,
		AiList:       []*protobuf.CHAPTERCELLINFO_P13{},
		AddFlagList:  []uint32{},
		DelFlagList:  []uint32{},
		BuffList:     []uint32{},
		CellFlagList: []*protobuf.CELLFLAG{},
	}

	data, err := proto.Marshal(sc)
	if err != nil {
		log.Fatal(err)
	}

	return data, 13105
}
