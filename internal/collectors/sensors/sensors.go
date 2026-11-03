// Package sensors reads hardware sensors (temperatures, fans, voltages, power...) from
// /sys/class/hwmon, see https://docs.kernel.org/hwmon/sysfs-interface.html
package sensors

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// A variable so that tests can point it at a fake tree
var hwmonDir = "/sys/class/hwmon"

type Chip struct {
	// Driver name, e.g. "k10temp", "nvme", "amdgpu"
	Name string `json:"name"`
	// Device the chip belongs to, e.g. "nvme0", "0000:04:00.0"
	Device string `json:"device,omitempty"`
	// Battery status for chips of batteries: "Charging", "Discharging", "Full", "Not charging"...
	BatteryStatus string   `json:"batteryStatus,omitempty"`
	Sensors       []Sensor `json:"sensors"`
}

type SensorType string

const (
	Temperature SensorType = "temperature" // °C
	Fan         SensorType = "fan"         // RPM
	Voltage     SensorType = "voltage"     // V
	Current     SensorType = "current"     // A
	Power       SensorType = "power"       // W
	Energy      SensorType = "energy"      // J
	Frequency   SensorType = "frequency"   // Hz
	Humidity    SensorType = "humidity"    // %
)

type Sensor struct {
	// sysfs prefix, e.g. "temp1"
	ID    string     `json:"id"`
	Type  SensorType `json:"type"`
	Label string     `json:"label,omitempty"`
	// Values in the unit of the type, limits are absent when the chip doesn't report them
	Value    float64  `json:"value"`
	Min      *float64 `json:"min,omitempty"`
	Max      *float64 `json:"max,omitempty"`
	Critical *float64 `json:"critical,omitempty"`
	// The chip reports the value is out of its limits
	Alarm bool `json:"alarm,omitempty"`
}

// Order of the sensors of a chip, most interesting first
var typeOrder = []SensorType{Temperature, Fan, Power, Voltage, Current, Frequency, Energy, Humidity}

// sysfs prefixes and the factor converting their values to the units above
var types = map[string]struct {
	sensorType SensorType
	scale      float64
}{
	"temp":     {Temperature, 1e-3}, // millidegree Celsius
	"fan":      {Fan, 1},
	"in":       {Voltage, 1e-3}, // millivolt
	"curr":     {Current, 1e-3}, // milliampere
	"power":    {Power, 1e-6},   // microwatt
	"energy":   {Energy, 1e-6},  // microjoule
	"freq":     {Frequency, 1},
	"humidity": {Humidity, 1e-3}, // milli-percent
}

// Matches the value file of a sensor: "temp1_input", "power1_average"...
var valueFile = regexp.MustCompile(`^([a-z]+)(\d+)_(input|average)$`)

// List reads all sensors of all hwmon chips. Unreadable sensors are skipped: some drivers
// refuse reads while their device sleeps instead of waking it up.
func List() ([]Chip, error) {
	dirs, err := filepath.Glob(filepath.Join(hwmonDir, "hwmon*"))
	if err != nil {
		return nil, err
	}
	chips := make([]Chip, 0, len(dirs))
	for _, dir := range dirs {
		chip := Chip{Name: readString(filepath.Join(dir, "name")), Sensors: []Sensor{}}
		if device, err := filepath.EvalSymlinks(filepath.Join(dir, "device")); err == nil {
			chip.Device = filepath.Base(device)
			// Batteries are power_supply devices, see sysfs-class-power
			if readString(filepath.Join(device, "type")) == "Battery" {
				chip.BatteryStatus = readString(filepath.Join(device, "status"))
			}
		}

		files, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		seen := make(map[string]bool)
		for _, f := range files {
			m := valueFile.FindStringSubmatch(f.Name())
			if m == nil {
				continue
			}
			t, ok := types[m[1]]
			id := m[1] + m[2]
			// Power is reported as _input or _average, _input wins
			if !ok || (seen[id] && m[3] == "average") {
				continue
			}
			value, ok := readNumber(filepath.Join(dir, f.Name()), t.scale)
			if !ok {
				continue
			}
			if seen[id] {
				chip.Sensors = slices.DeleteFunc(chip.Sensors, func(s Sensor) bool { return s.ID == id })
			}
			seen[id] = true

			prefix := filepath.Join(dir, id)
			sensor := Sensor{
				ID:       id,
				Type:     t.sensorType,
				Label:    readString(prefix + "_label"),
				Value:    value,
				Min:      readLimit(prefix+"_min", t.scale),
				Max:      readLimit(prefix+"_max", t.scale),
				Critical: readLimit(prefix+"_crit", t.scale),
			}
			for _, alarm := range []string{"_alarm", "_max_alarm", "_crit_alarm"} {
				if v, ok := readNumber(prefix+alarm, 1); ok && v != 0 {
					sensor.Alarm = true
				}
			}
			chip.Sensors = append(chip.Sensors, sensor)
		}
		if len(chip.Sensors) == 0 {
			continue
		}
		// Most battery drivers (e.g. ACPI) report the rate without a sign, the status tells the direction
		if chip.BatteryStatus == "Discharging" {
			for i := range chip.Sensors {
				s := &chip.Sensors[i]
				if (s.Type == Power || s.Type == Current) && s.Value > 0 {
					s.Value = -s.Value
				}
			}
		}
		slices.SortFunc(chip.Sensors, func(a, b Sensor) int {
			if a.Type != b.Type {
				return slices.Index(typeOrder, a.Type) - slices.Index(typeOrder, b.Type)
			}
			return compareIDs(a.ID, b.ID)
		})
		chips = append(chips, chip)
	}
	slices.SortFunc(chips, func(a, b Chip) int {
		return strings.Compare(a.Name+a.Device, b.Name+b.Device)
	})
	return chips, nil
}

// compareIDs sorts "temp2" before "temp10".
func compareIDs(a, b string) int {
	na, _ := strconv.Atoi(strings.TrimLeft(a, "abcdefghijklmnopqrstuvwxyz"))
	nb, _ := strconv.Atoi(strings.TrimLeft(b, "abcdefghijklmnopqrstuvwxyz"))
	return na - nb
}

func readString(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func readNumber(path string, scale float64) (float64, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(string(data)), 64)
	if err != nil {
		return 0, false
	}
	return v * scale, true
}

// readLimit reads a limit. Some drivers report 0 for limits they don't have, those are dropped.
func readLimit(path string, scale float64) *float64 {
	v, ok := readNumber(path, scale)
	if !ok || v == 0 {
		return nil
	}
	return &v
}
