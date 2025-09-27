package enterprise

import (
	"context"
	"fmt"
	"miner_game_project/gear"
	"miner_game_project/miner"
	"miner_game_project/types"
	"sync"
	"time"
)

type EnterpriseSerivce struct {
	Miners      []miner.Miner
	MinersTotal int
	CoalCounter types.Coal
	Gear        map[string]gear.Gear
	StartedAt   time.Time
	mtx         sync.RWMutex
}

func NewEnterpriseService() *EnterpriseSerivce {
	return &EnterpriseSerivce{
		Miners:      []miner.Miner{},
		MinersTotal: 0,
		CoalCounter: 0,
		Gear:        gear.NewGear(),
		StartedAt:   time.Now(),
		mtx:         sync.RWMutex{},
	}
}

func (e *EnterpriseSerivce) PassiveIncome(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(1 * time.Second):
			e.mtx.Lock()
			e.CoalCounter += 1
			e.mtx.Unlock()
		}
	}
}

func (e *EnterpriseSerivce) HireMiner(ctx context.Context, minerClass string) (types.MinerInfo, error) {
	e.mtx.Lock()
	defer e.mtx.Unlock()
	var minerInfo types.MinerInfo
	var newMiner *miner.NewMiner

	switch minerClass {
	case "smallMiner":
		newMiner = miner.NewSmallMiner()
	case "mediumMiner":
		newMiner = miner.NewMediumMiner()
	case "strongMiner":
		newMiner = miner.NewStrongMiner()
	default:
		return types.MinerInfo{}, ErrMinerClassNotExists
	}

	if e.CoalCounter >= newMiner.HourCost {
		e.MinersTotal += 1
		e.CoalCounter -= newMiner.HourCost
		minerInfo = newMiner.Info()
		e.Miners = append(e.Miners, newMiner)
		minersCh := newMiner.Run(ctx)
		go func() {
			for coal := range minersCh {
				e.mtx.Lock()
				e.CoalCounter += coal
				e.mtx.Unlock()
			}
		}()
	} else {
		return types.MinerInfo{}, fmt.Errorf("недостаточно угля для найма %v", minerClass)
	}
	return minerInfo, nil
}

func (e *EnterpriseSerivce) GetAllMinersInfo() *[]types.MinerInfo {
	e.mtx.Lock()
	defer e.mtx.Unlock()
	minersInfo := []types.MinerInfo{}

	for _, miner := range e.Miners {
		minerInfo := miner.Info()
		if minerInfo.EnergyCount > 0 {
			minersInfo = append(minersInfo, minerInfo)
		}
	}
	return &minersInfo
}

func (e *EnterpriseSerivce) GetMinerInfo(minerClass string) (types.MinerInfo, error) {
	e.mtx.Lock()
	defer e.mtx.Unlock()
	var newMiner *miner.NewMiner

	switch minerClass {
	case "smallMiner":
		newMiner = miner.NewSmallMiner()
	case "mediumMiner":
		newMiner = miner.NewMediumMiner()
	case "strongMiner":
		newMiner = miner.NewStrongMiner()
	default:
		return types.MinerInfo{}, ErrMinerClassNotExists
	}

	minerInfo := newMiner.Info()
	return minerInfo, nil
}

func (e *EnterpriseSerivce) GetMinersInfo() []types.MinerInfo {
	e.mtx.Lock()
	defer e.mtx.Unlock()
	minersInfo := []types.MinerInfo{}

	minersInfo = append(minersInfo, miner.NewSmallMiner().Info())
	minersInfo = append(minersInfo, miner.NewMediumMiner().Info())
	minersInfo = append(minersInfo, miner.NewStrongMiner().Info())

	return minersInfo
}

func (e *EnterpriseSerivce) GetEnterpriseInfo() *EnterpriseSerivce {
	e.mtx.Lock()
	defer e.mtx.Unlock()
	return e
}

func (e *EnterpriseSerivce) BuyGear(gearClass string) (gear.Gear, error) {
	e.mtx.Lock()
	defer e.mtx.Unlock()
	var newGear gear.Gear
	switch gearClass {
	case "pickaxe":
		newGear = gear.NewPickaxe()
	case "vent":
		newGear = gear.NewVent()
	case "trolleys":
		newGear = gear.NewTrolleys()
	default:
		return gear.Gear{}, gear.ErrGearClassNotExists
	}

	gearMap := e.Gear
	if isBought := gearMap[gearClass].IsBought; isBought {
		return gear.Gear{}, gear.ErrGearAlreadyBought
	} else {
		if e.CoalCounter >= newGear.GearPrice {
			e.CoalCounter -= newGear.GearPrice
			gearObj := gearMap[gearClass]
			gearObj.IsBought = true
			gearMap[gearClass] = gearObj
			return newGear, nil
		} else {
			return gear.Gear{}, fmt.Errorf("you don't have enough coal to buy '%v'", gearClass)
		}
	}
}

func (e *EnterpriseSerivce) GetAllGearInfo() map[string]gear.Gear {
	e.mtx.Lock()
	defer e.mtx.Unlock()
	return e.Gear
}

func (e *EnterpriseSerivce) GetGearInfo(gearClass string) (gear.Gear, error) {
	e.mtx.Lock()
	defer e.mtx.Unlock()
	gearInfo := gear.Gear{}
	switch gearClass {
	case "pickaxe":
		gearInfo = gear.NewPickaxe()
	case "vent":
		gearInfo = gear.NewVent()
	case "trolleys":
		gearInfo = gear.NewTrolleys()
	default:
		return gear.Gear{}, gear.ErrGearClassNotExists
	}
	return gearInfo, nil
}

func (e *EnterpriseSerivce) GetAllGearsInfo() []gear.Gear {
	e.mtx.Lock()
	defer e.mtx.Unlock()
	gearsInfo := []gear.Gear{}

	gearsInfo = append(gearsInfo, gear.NewPickaxe())
	gearsInfo = append(gearsInfo, gear.NewVent())
	gearsInfo = append(gearsInfo, gear.NewTrolleys())

	return gearsInfo
}

func (e *EnterpriseSerivce) GetAllGear() map[string]gear.Gear {
	return e.Gear
}
