package model

import (
	pb "sdn/api"
)

// структура суперов команда
type Team struct {
	Heroes  []*pb.Hero
	Version int
}
