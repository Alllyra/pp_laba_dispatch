package hero

import (
	pb "sdn/api"
)

type Team struct {
	Heroes  []*pb.Hero
	Version int
}
