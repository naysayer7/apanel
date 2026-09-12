package collectors

import (
	"log"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
)

var cpusLoadMutex = &sync.Mutex{}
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
	cpusLoadMutex.Lock()
	defer cpusLoadMutex.Unlock()
	cpusLoadAvg = load
}

func GetCpusLoad() []float64 {
	cpusLoadMutex.Lock()
	defer cpusLoadMutex.Unlock()
	return cpusLoadAvg
}
