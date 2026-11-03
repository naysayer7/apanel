package collectors

import (
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/net"
)

const (
	networkInterval    = 1 * time.Second
	networkHistorySize = 60
)

type NetworkInterface struct {
	Name     string   `json:"name"`
	MTU      int      `json:"mtu"`
	MAC      string   `json:"mac"`
	Addrs    []string `json:"addrs"`
	Up       bool     `json:"up"`
	Loopback bool     `json:"loopback"`
	// Virtual interfaces (bridges, veth pairs, tunnels...) have no backing device
	Virtual bool `json:"virtual"`

	// Totals since boot
	RxBytes   uint64 `json:"rxBytes"`
	TxBytes   uint64 `json:"txBytes"`
	RxPackets uint64 `json:"rxPackets"`
	TxPackets uint64 `json:"txPackets"`
	RxErrors  uint64 `json:"rxErrors"`
	TxErrors  uint64 `json:"txErrors"`
	RxDropped uint64 `json:"rxDropped"`
	TxDropped uint64 `json:"txDropped"`

	// Bytes per second, oldest first, the last one is the current rate
	RxRate []float64 `json:"rxRate"`
	TxRate []float64 `json:"txRate"`
}

var networkMutex = &sync.Mutex{}
var networkInterfaces []NetworkInterface

// StartNetworkCollector starts a goroutine that samples network interface counters every second
// and keeps the transfer rates of the last minute.
func StartNetworkCollector() {
	go func() {
		previous := make(map[string]net.IOCountersStat)
		history := make(map[string]*NetworkInterface)
		lastSample := time.Now()
		for {
			counters, err := net.IOCounters(true)
			now := time.Now()
			if err != nil {
				log.Printf("Error collecting network counters: %v", err)
			} else {
				setNetworkInterfaces(sampleNetwork(counters, previous, history, now.Sub(lastSample).Seconds()))
			}
			lastSample = now
			time.Sleep(networkInterval)
		}
	}()
	log.Println("Started network collector")
}

func sampleNetwork(counters []net.IOCountersStat, previous map[string]net.IOCountersStat, history map[string]*NetworkInterface, seconds float64) []NetworkInterface {
	interfaces, err := net.Interfaces()
	if err != nil {
		log.Printf("Error listing network interfaces: %v", err)
	}
	infos := make(map[string]net.InterfaceStat, len(interfaces))
	for _, i := range interfaces {
		infos[i.Name] = i
	}

	result := make([]NetworkInterface, 0, len(counters))
	seen := make(map[string]bool, len(counters))
	for _, c := range counters {
		seen[c.Name] = true
		h, ok := history[c.Name]
		if !ok {
			h = &NetworkInterface{RxRate: []float64{}, TxRate: []float64{}}
			history[c.Name] = h
		}
		if prev, ok := previous[c.Name]; ok && seconds > 0 {
			h.RxRate = appendRate(h.RxRate, rate(prev.BytesRecv, c.BytesRecv, seconds))
			h.TxRate = appendRate(h.TxRate, rate(prev.BytesSent, c.BytesSent, seconds))
		}
		previous[c.Name] = c

		info := infos[c.Name]
		addrs := make([]string, 0, len(info.Addrs))
		for _, a := range info.Addrs {
			addrs = append(addrs, a.Addr)
		}
		_, err := os.Stat(filepath.Join("/sys/class/net", c.Name, "device"))

		result = append(result, NetworkInterface{
			Name:      c.Name,
			MTU:       info.MTU,
			MAC:       info.HardwareAddr,
			Addrs:     addrs,
			Up:        slices.Contains(info.Flags, "up"),
			Loopback:  slices.Contains(info.Flags, "loopback"),
			Virtual:   err != nil,
			RxBytes:   c.BytesRecv,
			TxBytes:   c.BytesSent,
			RxPackets: c.PacketsRecv,
			TxPackets: c.PacketsSent,
			RxErrors:  c.Errin,
			TxErrors:  c.Errout,
			RxDropped: c.Dropin,
			TxDropped: c.Dropout,
			// Copies: the history slices keep changing after this sample is published
			RxRate: slices.Clone(h.RxRate),
			TxRate: slices.Clone(h.TxRate),
		})
	}

	// Forget removed interfaces (e.g. veth pairs of stopped containers)
	for name := range history {
		if !seen[name] {
			delete(history, name)
			delete(previous, name)
		}
	}
	return result
}

func rate(prev, current uint64, seconds float64) float64 {
	// Counters reset when an interface is recreated
	if current < prev {
		return 0
	}
	return float64(current-prev) / seconds
}

func appendRate(rates []float64, value float64) []float64 {
	rates = append(rates, value)
	if len(rates) > networkHistorySize {
		rates = rates[len(rates)-networkHistorySize:]
	}
	return rates
}

func setNetworkInterfaces(interfaces []NetworkInterface) {
	networkMutex.Lock()
	defer networkMutex.Unlock()
	networkInterfaces = interfaces
}

func GetNetworkInterfaces() []NetworkInterface {
	networkMutex.Lock()
	defer networkMutex.Unlock()
	return networkInterfaces
}
