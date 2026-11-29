package story

import (
	"Shinano/protobuf"
)

func GetMvp(statistic []*protobuf.STATISTICSINFO) uint32 {
	var mvp uint32

	var buf uint32
	for _, ship := range statistic {
		if ship.GetDamageCause() > buf {
			buf = ship.GetDamageCause()
			mvp = ship.GetShipId()
		}
	}

	return mvp
}

func (s *Chapter) BattleComplete(statistic []*protobuf.STATISTICSINFO, enemyId uint32) uint32 {
	for i := range s.Enemies {
		if s.Enemies[i].Id != enemyId {
			continue
		}

		s.Enemies[i].Status = EnemyDefeated
		break
	}

	s.BossRefresh--

	return GetMvp(statistic)
}
