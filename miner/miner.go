package miner

import (
	"context"
	"fmt"
	"miner_game_project/types"
	"sync"
	"time"
)

type Miner interface {
	Run(ctx context.Context) <-chan types.Coal
	Info() types.MinerInfo
}

type NewMiner struct {
	MinerClass   string
	HourCost     types.Coal
	EnergyAmount int
	CoalEarns    types.Coal
	RestTime     int
	mtx          sync.Mutex
}

func NewSmallMiner() *NewMiner {
	return &NewMiner{
		MinerClass:   "smallMiner",
		HourCost:     5,
		EnergyAmount: 30,
		CoalEarns:    1,
		RestTime:     3,
		mtx:          sync.Mutex{},
	}
}

func NewMediumMiner() *NewMiner {
	return &NewMiner{
		MinerClass:   "mediumMiner",
		HourCost:     50,
		EnergyAmount: 45,
		CoalEarns:    3,
		RestTime:     2,
		mtx:          sync.Mutex{},
	}
}

func NewStrongMiner() *NewMiner {
	return &NewMiner{
		MinerClass:   "strongMiner",
		HourCost:     450,
		EnergyAmount: 60,
		CoalEarns:    10,
		RestTime:     1,
		mtx:          sync.Mutex{},
	}
}

func (m *NewMiner) Run(ctx context.Context) <-chan types.Coal {
	ch := make(chan types.Coal)
	go func() {
		defer close(ch)
		energyCount := m.EnergyAmount
		for i := 1; i <= energyCount; i++ {
			select {
			case <-ctx.Done():
				fmt.Println("Miner has finished work.")
				return
			default:
				ch <- m.CoalEarns
				m.mtx.Lock()
				if m.MinerClass == "strongMiner" {
					m.CoalEarns += 3
				}
				m.mtx.Unlock()
			}
			select {
			case <-ctx.Done():
				fmt.Println("Miner has finished work.")
				return
			case <-time.After(time.Duration(m.RestTime) * time.Second):
				m.mtx.Lock()
				m.EnergyAmount -= 1
				m.mtx.Unlock()
			}

		}
	}()
	return ch
}

func (m *NewMiner) Info() types.MinerInfo {
	info := types.MinerInfo{
		MinerClass:    m.MinerClass,
		HourCost:      m.HourCost,
		EnergyCount:   m.EnergyAmount,
		CoalPerMining: m.CoalEarns,
		RestTime:      m.RestTime,
	}
	return info
}
