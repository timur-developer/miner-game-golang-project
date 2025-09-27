package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gorilla/mux"
	"miner_game_project/enterprise"
	"miner_game_project/gear"
	"net/http"
	"strconv"
	"time"
)

type HTTPHandlers struct {
	enterpriseService *enterprise.EnterpriseSerivce
	ctx               context.Context
	ctxCancel         context.CancelFunc
}

func NewHTTPHandlers(ctx context.Context, ctxCancel context.CancelFunc, enterpriseServer *enterprise.EnterpriseSerivce) *HTTPHandlers {
	return &HTTPHandlers{
		enterpriseService: enterpriseServer,
		ctx:               ctx,
		ctxCancel:         ctxCancel,
	}
}

func (h *HTTPHandlers) NewMinerHandler(w http.ResponseWriter, r *http.Request) {
	var minerDTO CreateMinerDTO
	if err := json.NewDecoder(r.Body).Decode(&minerDTO); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	if err := minerDTO.ValidateForCreate(); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}
	minerInfo, err := h.enterpriseService.HireMiner(h.ctx, minerDTO.MinerClass)
	if err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		if errors.Is(err, enterprise.ErrMinerClassNotExists) {
			http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}
		return
	}

	b, err := json.MarshalIndent(minerInfo, "", "	")
	if err != nil {
		panic(err)
	}
	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Fail to write response:", err.Error())
		return
	}
}

func (h *HTTPHandlers) GetAllMinersHandler(w http.ResponseWriter, r *http.Request) {
	minerClass := r.URL.Query().Get("minerClass")
	minersInfo := h.enterpriseService.GetAllMinersInfo()
	minersDTO := []MinersDTO{}
	if minerClass == "" {
		for i, _ := range *minersInfo {
			minerInfo := (*minersInfo)[i]
			minerDTO := MinersDTO{
				MinerName:   fmt.Sprintf("Miner №%v", i+1),
				MinerClass:  minerInfo.MinerClass,
				EnergyCount: minerInfo.EnergyCount,
			}
			minersDTO = append(minersDTO, minerDTO)
		}
	} else {
		for i, _ := range *minersInfo {
			minerInfo := (*minersInfo)[i]
			if minerInfo.MinerClass == minerClass {
				minerDTO := MinersDTO{
					MinerName:   fmt.Sprintf("Miner №%v", i+1),
					MinerClass:  minerInfo.MinerClass,
					EnergyCount: minerInfo.EnergyCount,
				}
				minersDTO = append(minersDTO, minerDTO)
			}
		}
	}

	b, err := json.MarshalIndent(minersDTO, "", "	")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Fail to write response:", err.Error())
		return
	}
}

func (h *HTTPHandlers) GetMinerInfoHandler(w http.ResponseWriter, r *http.Request) {
	minerClass, _ := mux.Vars(r)["minerClass"]
	minerInfo, err := h.enterpriseService.GetMinerInfo(minerClass)
	if err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}
	b, err := json.MarshalIndent(minerInfo, "", "	")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Fail to write response:", err.Error())
		return
	}
}

func (h *HTTPHandlers) GetMinersInfoHandler(w http.ResponseWriter, r *http.Request) {
	minersInfo := h.enterpriseService.GetMinersInfo()

	b, err := json.MarshalIndent(minersInfo, "", "	")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Fail to write response:", err.Error())
		return
	}
}

func (h *HTTPHandlers) GetGearInfoHandler(w http.ResponseWriter, r *http.Request) {
	gearClass, _ := mux.Vars(r)["gearClass"]

	gearInfo, err := h.enterpriseService.GetGearInfo(gearClass)
	if err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		if errors.Is(err, gear.ErrGearClassNotExists) {
			http.Error(w, errDTO.ToString(), http.StatusNotFound)
			return
		} else {
			http.Error(w, errDTO.ToString(), http.StatusBadRequest)
			return
		}
	}
	gearInfoDTO := GearDTO{
		GearClass: gearClass,
		GearPrice: gearInfo.GearPrice,
	}

	b, err := json.MarshalIndent(gearInfoDTO, "", "	")
	if err != nil {
		panic(err)
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Fail to write response:", err.Error())
		return
	}
}

func (h *HTTPHandlers) BuyGearHandler(w http.ResponseWriter, r *http.Request) {
	gearCreateDTO := CreateGearDTO{}
	if err := json.NewDecoder(r.Body).Decode(&gearCreateDTO); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	if err := gearCreateDTO.ValidateForCreate(); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	newGear, err := h.enterpriseService.BuyGear(gearCreateDTO.GearClass)
	if err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		if errors.Is(err, gear.ErrGearAlreadyBought) {
			http.Error(w, errDTO.ToString(), http.StatusConflict)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}
		return
	}

	gearDTO := GearDTO{
		GearClass: newGear.GearClass,
		GearPrice: newGear.GearPrice,
	}
	b, err := json.MarshalIndent(gearDTO, "", "	")
	if err != nil {
		panic(err)
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Fail to write response:", err.Error())
		return
	}
}

func (h *HTTPHandlers) GetAllGearInfoHandler(w http.ResponseWriter, r *http.Request) {
	gearsDTO := []GearDTO{}
	gearsInfo := h.enterpriseService.GetAllGearsInfo()
	for _, newGear := range gearsInfo {
		gearDTO := GearDTO{
			GearClass: newGear.GearClass,
			GearPrice: newGear.GearPrice,
		}
		gearsDTO = append(gearsDTO, gearDTO)
	}

	b, err := json.MarshalIndent(gearsDTO, "", "	")
	if err != nil {
		panic(err)
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Fail to write response:", err.Error())
		return
	}
}

func (h *HTTPHandlers) GetAllGearHandler(w http.ResponseWriter, r *http.Request) {
	gearStatusStr := r.URL.Query().Get("isBought")
	allGear := h.enterpriseService.GetAllGear()
	suitableGear := make(map[string]gear.Gear)

	if gearStatusStr != "" {
		isBoughtBool, err := strconv.ParseBool(gearStatusStr)
		if err != nil {
			errDTO := ErrorDTO{
				Message: err.Error(),
				Time:    time.Now(),
			}
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}
		for key, value := range allGear {
			if value.IsBought == isBoughtBool {
				suitableGear[key] = value
			}
		}
	} else {
		suitableGear = allGear
	}

	b, err := json.MarshalIndent(suitableGear, "", "	")
	if err != nil {
		panic(err)
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Fail to write response:", err.Error())
		return
	}
}

func (h *HTTPHandlers) GetEnterpriseInfoHandler(w http.ResponseWriter, r *http.Request) {
	enterpriseInfo := h.enterpriseService.GetEnterpriseInfo()
	enterpriseDTO := EnterpriseDTO{
		EnterpriseBalance: enterpriseInfo.CoalCounter,
		MinersTotal:       enterpriseInfo.MinersTotal,
		StartedAt:         enterpriseInfo.StartedAt,
		Description:       fmt.Sprintf("Вы играете на протяжении %v секунд", time.Since(enterpriseInfo.StartedAt).Seconds()),
	}

	b, err := json.MarshalIndent(enterpriseDTO, "", "	")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Fail to write response:", err.Error())
		return
	}
}

func (h *HTTPHandlers) EndGameHandler(w http.ResponseWriter, r *http.Request) {
	ok := true
	for _, currGear := range h.enterpriseService.Gear {
		if !currGear.IsBought {
			ok = false
		}
	}
	if ok {
		enterpriseInfo := h.enterpriseService.GetEnterpriseInfo()
		msg := fmt.Sprintf("Игра окончена! Вы купили всё необходимое оборудование! Вы играли на протяжении %v секунд", time.Since(enterpriseInfo.StartedAt).Seconds())
		enterpriseDTO := EnterpriseDTO{
			EnterpriseBalance: enterpriseInfo.CoalCounter,
			MinersTotal:       enterpriseInfo.MinersTotal,
			StartedAt:         enterpriseInfo.StartedAt,
			Description:       msg,
		}

		w.WriteHeader(http.StatusOK)
		b, err := json.MarshalIndent(enterpriseDTO, "", "	")
		if err != nil {
			panic(err)
		}
		if _, err := w.Write(b); err != nil {
			fmt.Println("Fail to write response:", err.Error())
			return
		}

		go func() {
			time.Sleep(100 * time.Millisecond)
			h.ctxCancel()
			StopServer()
		}()
		fmt.Println(msg)
	} else {
		msg := fmt.Sprintf("вы купили не всё оборудование")
		errDTO := ErrorDTO{
			Message: msg,
			Time:    time.Now(),
		}
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
	}
}
