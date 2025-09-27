package api

import (
	"encoding/json"
	"errors"
	"miner_game_project/types"
	"time"
)

type ErrorDTO struct {
	Message string
	Time    time.Time
}

func (e ErrorDTO) ToString() string {
	b, err := json.MarshalIndent(e, "", "	")
	if err != nil {
		panic(err)
	}
	return string(b)
}

type CreateMinerDTO struct {
	MinerClass string `json:"minerClass"`
}

func (m CreateMinerDTO) ValidateForCreate() error {
	if m.MinerClass == "" {
		return errors.New("miner class is empty")
	}
	return nil
}

type MinersDTO struct {
	MinerName   string
	MinerClass  string
	EnergyCount int
}

type EnterpriseDTO struct {
	EnterpriseBalance types.Coal
	MinersTotal       int
	StartedAt         time.Time
	Description       string
}

type CreateGearDTO struct {
	GearClass string `json:"gearClass"`
}

func (g CreateGearDTO) ValidateForCreate() error {
	if g.GearClass == "" {
		return errors.New("gear class is empty")
	}
	return nil
}

type GearDTO struct {
	GearClass string
	GearPrice types.Coal
}
