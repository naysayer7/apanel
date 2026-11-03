package sensors

import (
	"os"
	"path/filepath"
	"testing"
)

func TestList(t *testing.T) {
	hwmonDir = t.TempDir()
	files := map[string]string{
		"hwmon0/name":           "k10temp\n",
		"hwmon0/temp10_input":   "30000\n",
		"hwmon0/temp2_input":    "95500\n",
		"hwmon0/temp2_label":    "Tctl\n",
		"hwmon0/temp2_max":      "90000\n",
		"hwmon0/temp2_crit":     "100000\n",
		"hwmon0/temp2_min":      "0\n",
		"hwmon0/temp2_alarm":    "1\n",
		"hwmon0/power1_average": "5000000\n",
		"hwmon0/power1_input":   "7500000\n",
		"hwmon0/fan1_input":     "1200\n",
		"hwmon0/pwm1":           "128\n",
		"hwmon0/in0_input":      "garbage\n",
		"hwmon1/name":           "ACAD\n",
	}
	for name, content := range files {
		path := filepath.Join(hwmonDir, name)
		os.MkdirAll(filepath.Dir(path), 0755)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	chips, err := List()
	if err != nil {
		t.Fatal(err)
	}
	// hwmon1 has no sensors and is left out
	if len(chips) != 1 || chips[0].Name != "k10temp" {
		t.Fatalf("chips: %+v", chips)
	}
	got := chips[0].Sensors
	wantIDs := []string{"temp2", "temp10", "fan1", "power1"}
	if len(got) != len(wantIDs) {
		t.Fatalf("got %d sensors, want %d: %+v", len(got), len(wantIDs), got)
	}
	for i, id := range wantIDs {
		if got[i].ID != id {
			t.Errorf("sensor %d: got %s, want %s", i, got[i].ID, id)
		}
	}

	temp := got[0]
	if temp.Type != Temperature || temp.Label != "Tctl" || temp.Value != 95.5 || !temp.Alarm {
		t.Errorf("temp2: %+v", temp)
	}
	if temp.Max == nil || *temp.Max != 90 || temp.Critical == nil || *temp.Critical != 100 {
		t.Errorf("temp2 limits: max %v, crit %v", temp.Max, temp.Critical)
	}
	if temp.Min != nil {
		t.Errorf("a zero limit means no limit, got min %v", *temp.Min)
	}
	if got[3].Value != 7.5 {
		t.Errorf("power1: _input should win over _average, got %v W", got[3].Value)
	}
}

func TestBatterySign(t *testing.T) {
	hwmonDir = t.TempDir()
	write := func(name, content string) {
		path := filepath.Join(hwmonDir, name)
		os.MkdirAll(filepath.Dir(path), 0755)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	battery := func(dir, status, power string) {
		// The device of a battery chip is its power_supply directory
		write(dir+"/name", "BAT0\n")
		write(dir+"/device/type", "Battery\n")
		write(dir+"/device/status", status+"\n")
		write(dir+"/power1_input", power+"\n")
		write(dir+"/curr1_input", "1500\n")
		write(dir+"/in0_input", "16000\n")
	}
	battery("hwmon0", "Discharging", "9500000")
	battery("hwmon1", "Charging", "16000000")
	// A driver that reports the sign itself must not be flipped back
	battery("hwmon2", "Discharging", "-8000000")

	chips, err := List()
	if err != nil {
		t.Fatal(err)
	}
	if len(chips) != 3 {
		t.Fatalf("chips: %+v", chips)
	}
	values := func(c Chip) map[SensorType]float64 {
		v := make(map[SensorType]float64)
		for _, s := range c.Sensors {
			v[s.Type] = s.Value
		}
		return v
	}
	byStatus := map[string][]map[SensorType]float64{}
	for _, c := range chips {
		byStatus[c.BatteryStatus] = append(byStatus[c.BatteryStatus], values(c))
	}

	charging := byStatus["Charging"][0]
	if charging[Power] != 16 || charging[Current] != 1.5 {
		t.Errorf("charging: %v", charging)
	}
	for _, discharging := range byStatus["Discharging"] {
		if discharging[Power] >= 0 || discharging[Current] != -1.5 {
			t.Errorf("discharging power and current should be negative: %v", discharging)
		}
		if discharging[Voltage] != 16 {
			t.Errorf("voltage keeps its sign: %v", discharging)
		}
	}
}
