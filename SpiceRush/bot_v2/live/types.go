// Package live connects the agent interface to the real game server: REST client, SSE
// stream with reconnects, server-clock estimation, action executor and the adapter that
// turns server state into agent views. It uses server ids; the adapter maps them to the
// dense indices the agent API uses.
package live

// AuctionSettings are the per-game auction values published by GET /game/state.
type AuctionSettings struct {
	BidCooldownMs        int   `json:"bidCooldownMs"`
	MaxBid               int64 `json:"maxBid"`
	MaxStoresPerTeam     int   `json:"maxStoresPerTeam"`
	MinBid               int64 `json:"minBid"`
	PollIntervalMs       int   `json:"pollIntervalMs"`
	RoundDurationSeconds int   `json:"roundDurationSeconds"`
	StartingBalance      int64 `json:"startingBalance"`
}

// StateStore is a store in GET /game/state. Owner is empty when unowned.
type StateStore struct {
	ID     int64   `json:"id"`
	Name   string  `json:"name"`
	Rating float64 `json:"rating"`
	Owner  string  `json:"owner"`
}

// StateZone is a zone in GET /game/state.
type StateZone struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Population int     `json:"population"`
	StoreIDs   []int64 `json:"storeIds"`
}

// GameState is GET /game/state.
type GameState struct {
	Phase            string            `json:"phase"`
	Tick             int               `json:"tick"`
	AuctionSettings  AuctionSettings   `json:"auctionSettings"`
	TeamDisplayNames map[string]string `json:"teamDisplayNames"`
	Stores           []StateStore      `json:"stores"`
	Zones            []StateZone       `json:"zones"`
}

// StoreDetail is GET /stores/{id}.
type StoreDetail struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	Rating        float64 `json:"rating"`
	ShelfCapacity int     `json:"shelfCapacity"`
	Owner         string  `json:"owner"`
}

// Supplier is one drill in GET /suppliers.
type Supplier struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	PricePerUnit    int64  `json:"pricePerUnit"`
	CapacityPerTick int    `json:"capacityPerTick"`
	UsedCapacity    int    `json:"usedCapacity"`
}

// Me is GET /teams/me.
type Me struct {
	TeamName    string `json:"teamName"`
	DisplayName string `json:"displayName"`
	Balance     int64  `json:"balance"`
}

// LBEntry is one row of the leaderboard (REST and the tick event).
type LBEntry struct {
	TeamName             string `json:"teamName"`
	Score                int64  `json:"score"`
	Balance              int64  `json:"balance"`
	TotalRevenue         int64  `json:"totalRevenue"`
	ClassificationStatus string `json:"classificationStatus"`
}

// TickEvent is the SSE "tick" event.
type TickEvent struct {
	Tick        int       `json:"tick"`
	Phase       string    `json:"phase"`
	Leaderboard []LBEntry `json:"leaderboard"`
}

// AuctionEvent is the SSE "auction" event. CurrentLeader and WinOutcome are empty when null.
type AuctionEvent struct {
	RoundID        int64    `json:"roundId"`
	StoreName      string   `json:"storeName"`
	ShelfCapacity  int      `json:"shelfCapacity"`
	CurrentHighBid int64    `json:"currentHighBid"`
	CurrentLeader  string   `json:"currentLeader"`
	EndsAtEpochMs  int64    `json:"endsAtEpochMs"`
	Restricted     bool     `json:"restricted"`
	Status         string   `json:"status"`
	WinOutcome     string   `json:"winOutcome"`
	ZoneNames      []string `json:"zoneNames"`
}

// MarketStore is one of our stores in the SSE "market" event.
type MarketStore struct {
	StoreID        int64   `json:"storeId"`
	StoreName      string  `json:"storeName"`
	Rating         float64 `json:"rating"`
	ShelfCapacity  int     `json:"shelfCapacity"`
	UsedShelfSpace int     `json:"usedShelfSpace"`
}

// MarketEvent is the SSE "market" event.
type MarketEvent struct {
	Stores []MarketStore `json:"stores"`
}

// ContractState is one live contract in the SSE "contracts" event.
type ContractState struct {
	ContractID      int64  `json:"contractId"`
	SupplierID      int64  `json:"supplierId"`
	StoreID         int64  `json:"storeId"`
	QuantityPerTick int    `json:"quantityPerTick"`
	OfferedPrice    int64  `json:"offeredPrice"`
	DurationTicks   int    `json:"durationTicks"`
	StartTick       *int64 `json:"startTick"`
	EndTick         int64  `json:"endTick"`
	Status          string `json:"status"`
}

// ContractsEvent is the SSE "contracts" event.
type ContractsEvent struct {
	Contracts []ContractState `json:"contracts"`
	Expired   []int64         `json:"expired"`
	Cancelled []int64         `json:"cancelled"`
}

// ZoneStoreStat is one store inside the SSE "zone-stats" event. OwnerTeam is empty when unowned.
type ZoneStoreStat struct {
	StoreID   int64   `json:"storeId"`
	StoreName string  `json:"storeName"`
	Rating    float64 `json:"rating"`
	OwnerTeam string  `json:"ownerTeam"`
}

// ZoneStat is one zone inside the SSE "zone-stats" event.
type ZoneStat struct {
	ZoneID     int64           `json:"zoneId"`
	ZoneName   string          `json:"zoneName"`
	Population int             `json:"population"`
	Stores     []ZoneStoreStat `json:"stores"`
}

// ZoneStatsEvent is the SSE "zone-stats" event.
type ZoneStatsEvent struct {
	Zones []ZoneStat `json:"zones"`
}

// ContractRequest is the body of POST /contracts (integers only).
type ContractRequest struct {
	SupplierID      int64 `json:"supplierId"`
	StoreID         int64 `json:"storeId"`
	QuantityPerTick int   `json:"quantityPerTick"`
	OfferedPrice    int64 `json:"offeredPrice"`
	DurationTicks   int   `json:"durationTicks"`
}
