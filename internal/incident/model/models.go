package model

import "sdn/internal/infra"

type Story struct{ Title, Text, District string }

type Template struct {
	Story
	Need  [5]int32
	Level int
}

type Call struct {
	Template
	ID, Status, Source string
	Until              int64
	Team               []int32
	Chance, XP         int
}

type Shift struct {
	Exhausted      bool
	Number         int
	Status         string
	PausedAt, Next int64
	Calls          []*Call
}

type Account struct {
	Hash    []byte
	Shift   Shift
	Pending []infra.Event
}
