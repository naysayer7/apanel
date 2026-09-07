package collectors

import (
	"log"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
)

var mutex = &sync.Mutex{}
var cpusLoadAvg []float64 = nil

// StartLoadCollector starts a goroutine that collects CPU load averages every second and stores them in the cpuLoadAvg variable.
func StartLoadCollector() {
	go func() {
		for {
			cpuLoad, err := cpu.Percent(500*time.Millisecond, true)
			if err != nil {
				log.Printf("Error collecting CPU load: %v", err)
				continue
			}
			setCpusLoad(cpuLoad)
		}
	}()
	log.Println("Started CPU load collector")
}

func setCpusLoad(load []float64) {
	mutex.Lock()
	defer mutex.Unlock()
	cpusLoadAvg = load
}

func GetCpusLoad() []float64 {
	mutex.Lock()
	defer mutex.Unlock()
	return cpusLoadAvg
}
