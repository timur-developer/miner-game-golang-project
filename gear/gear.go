package gear

import "miner_game_project/types"

type Gear struct {
	GearClass string
	GearPrice types.Coal
	IsBought  bool
}

func NewGear() map[string]Gear {
	gearMap := map[string]Gear{}
	gearMap["pickaxe"] = NewPickaxe()
	gearMap["vent"] = NewVent()
	gearMap["trolleys"] = NewTrolleys()
	return gearMap
}

func NewPickaxe() Gear {
	return Gear{
		GearClass: "pickaxe",
		GearPrice: 3000,
		IsBought:  false,
	}
}

func NewVent() Gear {
	return Gear{
		GearClass: "ventilation",
		GearPrice: 15000,
		IsBought:  false,
	}
}

func NewTrolleys() Gear {
	return Gear{
		GearClass: "trolleys",
		GearPrice: 50000,
		IsBought:  false,
	}
}
