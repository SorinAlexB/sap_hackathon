package twinbot

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
)

// Memory is what one round teaches the next: how rivals bid late, what stores cleared at, and
// the demand settings the calibrator measured. It is applied only to a similar game.
type Memory struct {
	Version    int
	MapStores  int
	Teams      int
	Jumps      []float64
	Rho        float64
	RhoLo      float64 `json:",omitempty"` // clearing-price ratio of ordinary stores (TierRho)
	RhoHi      float64 `json:",omitempty"` // and of premium stores
	DPC, K     float64
	PricesPaid []int64
}

const memoryVersion = 1

// Similar reports whether a game with this many stores and teams is close enough (within 25%).
func (m Memory) Similar(stores, teams int) bool {
	near := func(a, b int) bool {
		return a > 0 && b > 0 && math.Abs(float64(a-b)) <= 0.25*float64(b)
	}
	return m.Version == memoryVersion && near(m.MapStores, stores) && near(m.Teams, teams)
}

// LoadMemory reads a memory file; false if it is missing, unreadable or from another version.
func LoadMemory(path string) (Memory, bool) {
	var m Memory
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &m) != nil || m.Version != memoryVersion {
		return Memory{}, false
	}
	return m, true
}

// Save writes the memory atomically (temp file, then rename).
func (m Memory) Save(path string) error {
	b, err := json.MarshalIndent(m, "", " ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".memory-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	tmp.Close()
	return os.Rename(tmp.Name(), path)
}

// SetMemory gives the bot an earlier round's memory; it is applied in OnLobby if the game is similar.
func (b *Bot) SetMemory(m Memory) { b.memory = &m }

// Memory snapshots what this round taught.
func (b *Bot) Memory() Memory {
	jumps, rho, paid := b.auc.Observed()
	m := Memory{Version: memoryVersion, MapStores: b.lobbyStores, Teams: b.lobbyTeams, Jumps: jumps, Rho: rho, PricesPaid: paid}
	m.RhoLo, m.RhoHi = b.auc.Tiers()
	if b.cal != nil {
		if c := b.cal.Best(); c.Confident {
			m.DPC, m.K = c.DPC, c.K
		}
	}
	return m
}
