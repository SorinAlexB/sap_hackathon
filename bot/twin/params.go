// Package twin reproduces the game server's arithmetic exactly: shopping, ratings,
// contracts, refunds and scoring. It is pure (no I/O) and is shared by the live bot,
// the simulator and the tournament harness. Ported from SimulationEngine.java,
// ContractService.java, ContractRefundCalculator.java and ScoringService.java.
package twin

// Params are the per-game settings. Field defaults mirror GameProperties.java.
type Params struct {
	DPC              float64 // demandPerCustomer
	K                float64 // demandElasticityK
	FulfillTarget    float64
	RewardScale      float64
	PenaltyScale     float64
	RatingDeltaScale float64
	MinRating        float64
	MaxRating        float64
	InitialRating    float64
	CancelPenaltyPct int
	MaxContractFrac  float64
	PlayingTicks     int
	MaxStoresPerTeam int
	BidCooldownMs    int
	RoundSeconds     int
	TickMs           int
	StartingBalance  int64
	MinBid, MaxBid   int64
	MaxLiveContracts int
	MaxContracts     int
}

// DefaultParams returns the server defaults with the local practice game length.
func DefaultParams() Params {
	return Params{
		DPC: 1.5, K: 3, FulfillTarget: 0.8, RewardScale: 0.02, PenaltyScale: 0.05,
		RatingDeltaScale: 0.05, MinRating: 0.5, MaxRating: 5.0, InitialRating: 3.0,
		CancelPenaltyPct: 20, MaxContractFrac: 0.1, PlayingTicks: 50, MaxStoresPerTeam: 2,
		BidCooldownMs: 500, RoundSeconds: 10, TickMs: 2000, StartingBalance: 100000,
		MinBid: 1, MaxBid: 1000000, MaxLiveContracts: 256, MaxContracts: 5000,
	}
}
