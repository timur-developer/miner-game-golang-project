package types

type Coal int

type MinerInfo struct {
	MinerClass    string
	HourCost      Coal `json:"hourCost"`
	EnergyCount   int  `json:"energyCount"`
	CoalPerMining Coal `json:"'coalPerMining'"`
	RestTime      int  `json:"restTime"`
}

func NewMinerInfo(
	minerClass string,
	hourCost Coal,
	energyCount int,
	coalPerMining Coal,
	restTime int,
) *MinerInfo {
	return &MinerInfo{
		MinerClass:    minerClass,
		HourCost:      hourCost,
		EnergyCount:   energyCount,
		CoalPerMining: coalPerMining,
		RestTime:      restTime,
	}
}
