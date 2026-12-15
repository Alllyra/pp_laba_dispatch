package statistics

import (
	"sdn/internal/infra"
)

type Score struct{ Total, Success int }

type Report struct {
	History []infra.Event
	Ranking map[int32]Score
}
