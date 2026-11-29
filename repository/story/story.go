package story

import (
	"database/sql"
	"time"

	"Shinano/cfg"
	"Shinano/protobuf"

	"google.golang.org/protobuf/proto"
)

func GetChapterList(b *sql.DB) ([]*protobuf.CHAPTERINFO, error) {
	chapterList := []*protobuf.CHAPTERINFO{}
	rows, err := b.Query("select * from story")
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var id, killboss, killenemy uint32

		err := rows.Scan(&id, &killboss, &killenemy)
		if err != nil {
			return nil, err
		}

		chapterList = append(chapterList, &protobuf.CHAPTERINFO{
			Id:               &id,
			Progress:         proto.Uint32(100),
			KillBossCount:    &killboss,
			KillEnemyCount:   &killenemy,
			TakeBoxCount:     proto.Uint32(0),
			TodayDefeatCount: proto.Uint32(0),
			DefeatCount:      proto.Uint32(1),
			PassCount:        proto.Uint32(0),
		})
	}

	return chapterList, nil
}

func (s *Chapter) MapUpdate() []*protobuf.CHAPTERCELLINFO_P13 {
	update := []*protobuf.CHAPTERCELLINFO_P13{}
	diff, itemType := s.updateMap()

	if diff == nil {
		return nil
	}

	for _, d := range diff {
		update = append(update, &protobuf.CHAPTERCELLINFO_P13{
			Pos: &protobuf.CHAPTERCELLPOS_P13{
				Row:    proto.Uint32(uint32(d.Pos.y + s.Offset.y)),
				Column: proto.Uint32(uint32(d.Pos.x + s.Offset.x)),
			},
			ItemType: &itemType,
			ItemId:   &d.Id,
			ItemFlag: proto.Uint32(0),
			ItemData: proto.Uint32(0),
			ExtraId:  []uint32{},
		})
	}

	return update
}

func InitChapter(id uint32) *Chapter {
	var chap Chapter

	chap.initMap(id)
	chap.initEntities()
	chap.updateMap()

	return &chap
}

func (s *Chapter) StoryAct(actId uint32, y uint32, x uint32, b *sql.DB) []*protobuf.CHAPTERCELLPOS_P13 {
	movePath := []*protobuf.CHAPTERCELLPOS_P13{}

	switch actId {
	case 0:
		s.completeChapter(b)

	case 1:
		{
			path := s.bfs(point{
				x: int(x) - s.Offset.x,
				y: int(y) - s.Offset.y,
			})

			if len(path) == 0 {
				return movePath
			}

			for _, p := range path {
				buf := &protobuf.CHAPTERCELLPOS_P13{
					Row:    proto.Uint32(uint32(p.y + s.Offset.y)),
					Column: proto.Uint32(uint32(p.x + s.Offset.x)),
				}

				movePath = append(movePath, buf)
			}

			s.Player = path[len(path)-1]
		}
	}

	return movePath
}

func (c *Chapter) completeChapter(b *sql.DB) error {
	enemyCount := cfg.ChapterData[c.Id].BossSpawnKillCount
	_, err := b.Exec("insert into story (id,  killboss, killenemy) values (?, ?, ?)", c.Id, 1, enemyCount)
	if err != nil {
		return err
	}

	return nil
}

func (c *Chapter) StartChapter(shipId []uint32, fleetId *uint32) *protobuf.CURRENTCHAPTERINFO {
	mainGroup := c.getMainGroupList(shipId, *fleetId)
	bossLi := c.getBossList()

	return &protobuf.CURRENTCHAPTERINFO{
		Id:                  &c.Id,
		CellList:            c.getCellList(),
		MainGroupList:       []*protobuf.GROUPINCHAPTER_P13{mainGroup},
		CellFlagList:        bossLi,
		ChapterStrategyList: []*protobuf.STRATEGYINFO_P13{},
		FleetDuties: []*protobuf.FLEETDUTYKEYVALUEPAIR{
			{
				Key:   proto.Uint32(1),
				Value: proto.Uint32(3),
			},
		},
		Time:                  proto.Uint32(uint32(time.Now().Unix() + 43200)),
		AiList:                []*protobuf.CHAPTERCELLINFO_P13{},
		EscortList:            []*protobuf.CHAPTERCELLINFO_P13{},
		Round:                 proto.Uint32(0),
		LoopFlag:              proto.Uint32(1),
		ExtraFlagList:         []uint32{},
		IsSubmarineAutoAttack: proto.Uint32(1),
		OperationBuff:         []uint32{},
		ModelActCount:         proto.Uint32(0),
		BuffList:              []uint32{},
		ChapterHp:             proto.Uint32(0),
		KillCount:             proto.Uint32(0),
		InitShipCount:         proto.Uint32(6),
		ContinuousKillCount:   proto.Uint32(0),
		BattleStatistics:      []*protobuf.STRATEGYINFO_P13{},
		MoveStepCount:         proto.Uint32(0),
		StartTime:             proto.Uint32(uint32(time.Now().Unix())),
		SubmarineGroupList:    []*protobuf.GROUPINCHAPTER_P13{},
		SupportGroupList:      []*protobuf.GROUPINCHAPTER_P13{},
	}
}
