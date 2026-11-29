package constructor

import (
	"log"

	"Shinano/protobuf"

	"google.golang.org/protobuf/proto"
)

func (b *Builder) Build_40004(msg *[]byte) ([]byte, int) {
	cs := &protobuf.CS_40003{}
	if err := proto.Unmarshal(*msg, cs); err != nil {
		log.Fatal(err)
	}

	mvp := b.Chapter.BattleComplete(cs.GetStatistics(), cs.GetData())

	sc := &protobuf.SC_40004{
		Result:        proto.Uint32(0),
		DropInfo:      []*protobuf.DROPINFO{},
		ExtraDropInfo: []*protobuf.DROPINFO{},
		PlayerExp:     proto.Uint32(0),
		ShipExpList:   []*protobuf.SHIP_EXP{},
		Mvp:           proto.Uint32(mvp),
		CommanderExp:  []*protobuf.COMMANDER_EXP{},
		HpDropInfo:    []*protobuf.HPDROPINFO{},
	}

	data, err := proto.Marshal(sc)
	if err != nil {
		log.Fatal(err)
	}

	return data, 40004
}
