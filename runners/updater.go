package runners

import (
	"log"
	"sync"
	"time"

	"github.com/Anbcorp/sa3toNMEA/website"
	nmea "github.com/Anbcorp/sa_nmea"
)

type Updater struct {
	Task
	Boat  *nmea.NMEABoat
	mutex *sync.RWMutex
}

func NewUpdater(d int, b *nmea.NMEABoat, m *sync.RWMutex) Updater {
	var nu Updater
	nu.Task = NewTask(d)
	nu.Boat = b
	nu.mutex = m

	return nu
}

func (upd Updater) Update() {
	log.Println("Refreshing boat data...")
	nuBoat := website.GetBoatData()
	upd.mutex.Lock()
	/* 	newHdg := int(upd.Boat.Hdg+45) % 360
	   	newCog := int(upd.Boat.Cog+45) % 360
	   	upd.Boat.Hdg = float64(newHdg)
	   	upd.Boat.Cog = float64(newCog)
	   	log.Printf("Update: %d\n", int(upd.Boat.Cog)) */
	upd.Boat.Latitude = nuBoat.Latitude
	upd.Boat.Longitude = nuBoat.Longitude
	upd.Boat.Hdg = nuBoat.Hdg
	upd.Boat.Spd = nuBoat.Spd
	upd.Boat.Cog = nuBoat.Cog
	upd.Boat.Sog = nuBoat.Sog
	upd.Boat.Twa = nuBoat.Twa
	upd.Boat.Tws = nuBoat.Tws
	upd.Boat.Awa = nuBoat.Awa
	upd.Boat.Aws = nuBoat.Aws
	upd.Boat.Timestamp = time.Now().UTC()
	upd.mutex.Unlock()
}

func (upd Updater) Run() {
	for {
		select {
		case <-upd.Done:
			upd.Ticker.Stop()
			return
		case <-upd.Ticker.C:
			upd.Update()
		}
	}
}

func (upd Updater) Stop() {
	upd.Done <- true
}
