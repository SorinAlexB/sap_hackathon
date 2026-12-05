package twinbot

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"spicerush/agent"
)

func TestMemoryRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "m.json")
	m := Memory{Version: memoryVersion, MapStores: 60, Teams: 20, Jumps: []float64{0, 500}, Rho: 0.4, DPC: 1.66, K: 3, PricesPaid: []int64{5, 61406}}
	if err := m.Save(p); err != nil {
		t.Fatal(err)
	}
	got, ok := LoadMemory(p)
	if !ok || !reflect.DeepEqual(got, m) {
		t.Errorf("got %+v ok %v", got, ok)
	}
}

func TestCorruptMemoryIgnored(t *testing.T) {
	p := filepath.Join(t.TempDir(), "m.json")
	os.WriteFile(p, []byte("{not json"), 0o644)
	if _, ok := LoadMemory(p); ok {
		t.Error("corrupt file must be ignored")
	}
	if _, ok := LoadMemory(filepath.Join(t.TempDir(), "missing.json")); ok {
		t.Error("missing file must be ignored")
	}
}

func worldOf(stores, teams int) agent.WorldView {
	v := agent.WorldView{P: params(500)}
	v.Stores = make([]agent.StoreInfo, stores)
	v.Teams = make([]agent.TeamInfo, teams)
	return v
}

func TestMemoryIgnoredWhenGameDiffers(t *testing.T) {
	b := New("twin", DefaultParams(), 1)
	b.SetMemory(Memory{Version: memoryVersion, MapStores: 24, Teams: 8, Jumps: []float64{900, 900, 900}, Rho: 0.2})
	b.OnLobby(worldOf(60, 20))
	if j, _, _ := b.auc.Observed(); len(j) != 0 {
		t.Errorf("memory from a 24-store game applied to a 60-store game: %v", j)
	}
}

func TestSeededMemoryIsUsedFromRoundOne(t *testing.T) {
	b := New("twin", DefaultParams(), 1)
	b.SetMemory(Memory{Version: memoryVersion, MapStores: 60, Teams: 20, Jumps: []float64{500, 500, 500}, Rho: 0.4, DPC: 1.66, K: 3})
	b.OnLobby(worldOf(58, 20))
	j, rho, _ := b.auc.Observed()
	if len(j) != 3 || rho != 0.4 {
		t.Errorf("jumps %v rho %v", j, rho)
	}
	if c := b.cal.Best(); c.DPC != 1.66 {
		t.Errorf("calibration should start from the remembered demand: %+v", c)
	}
}
