// Package agent defines the decision interface shared by the simulator and the live bot.
// Views carry only what the real API exposes to a team; IDs are dense indices.
package agent

import "spicerush/twin"

// StoreInfo is the public state of a store.
type StoreInfo struct {
	ID     int
	Name   string
	Shelf  int
	Zones  []int
	Owner  int // team index, -1 = unowned
	Rating float64
}

// ZoneInfo is a zone and the stores that serve it.
type ZoneInfo struct {
	ID     int
	Pop    int
	Stores []int
}

// SupplierInfo is the public state of a drill.
type SupplierInfo struct {
	ID    int
	Price int64
	Cap   int
	Used  int
}

// TeamInfo is what the leaderboard and ownership reveal about a team.
type TeamInfo struct {
	Cash    int64
	Revenue int64
	Stores  int
}

// WorldView is the public world. Slices are shared and must be treated as read-only.
type WorldView struct {
	Me        int
	P         twin.Params // announced/assumed settings; may differ from the truth until calibrated
	Stores    []StoreInfo
	Zones     []ZoneInfo
	Suppliers []SupplierInfo
	Teams     []TeamInfo
}

// Round is an open auction round as last broadcast by the server.
type Round struct {
	ID      int
	Store   int
	HighBid int64
	Leader  int // -1 = none
	MsLeft  int // time to the deadline on the server clock
}

// ClosedRound is a finished auction round. Winner is -1 when the store stayed unowned.
type ClosedRound struct {
	Store   int
	Winner  int
	Price   int64
	HighBid int64
}

// AuctionView is the state of the auction for one team.
type AuctionView struct {
	WorldView
	Open      []Round
	Remaining []int // stores not yet auctioned (excludes open rounds)
	Closed    []ClosedRound
	SafeMs    int // send a bid no later than this many ms before the deadline
}

// OwnStore is the private state of a store we own.
type OwnStore struct {
	ID    int
	Stock int
	Price int64 // 0 = never set
}

// TickView is the state after a completed tick (Tick 0 = PLAYING just started).
type TickView struct {
	WorldView
	Tick      int
	Mine      []OwnStore
	Contracts []twin.Contract // our QUEUED/ACTIVE contracts
}

// Bid is an auction bid.
type Bid struct {
	RoundID int
	Amount  int64
}

// Action kinds.
const (
	SetPrice = iota
	Submit
	Cancel
)

// Action is a PLAYING-phase request. Price is the selling price for SetPrice and the offered price for Submit.
type Action struct {
	Kind                      int
	Store, Supplier, Qty, Dur int
	ContractID                int
	Price                     int64
}

// Agent plays one team.
type Agent interface {
	Name() string
	OnLobby(v WorldView)
	// OnAuction is called on every auction time slice. Returned actions may only be SetPrice.
	OnAuction(v AuctionView) ([]Bid, []Action)
	// OnTick is called once at PLAYING start (Tick 0) and once after every tick.
	OnTick(v TickView) []Action
}

// OwnedBy lists the store ids a team owns.
func (v WorldView) OwnedBy(team int) []int {
	var out []int
	for _, s := range v.Stores {
		if s.Owner == team {
			out = append(out, s.ID)
		}
	}
	return out
}

// AvgListPrice and MinListPrice summarise the drills.
func (v WorldView) AvgListPrice() float64 {
	var sum float64
	for _, s := range v.Suppliers {
		sum += float64(s.Price)
	}
	if len(v.Suppliers) == 0 {
		return 0
	}
	return sum / float64(len(v.Suppliers))
}

func (v WorldView) MinListPrice() int64 {
	var m int64
	for i, s := range v.Suppliers {
		if i == 0 || s.Price < m {
			m = s.Price
		}
	}
	return m
}

// R is the reservation price under the view's parameters.
func (v WorldView) R() float64 { return twin.Reservation(v.P, v.AvgListPrice()) }
