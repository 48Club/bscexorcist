// Package bscexorcist provides sandwich attack detection for BSC transaction bundles.
package bscexorcist

import (
	"fmt"

	"github.com/48Club/bscexorcist/protocols"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// DetectSandwichForBundle analyzes a bundle of transaction logs to identify potential sandwich attacks.
// Returns an error if a sandwich pattern is detected in any pool within the bundle.
func DetectSandwichForBundle(bundleLogs [][]*types.Log) error {
	if len(bundleLogs) < 3 {
		return nil
	}

	poolDirections := make(map[common.Address][]swapDirections)
	for _, txLogs := range bundleLogs {
		// Each entry represents one transaction, so a split swap can only
		// contribute one leg of a match on this pool.
		for poolID, directions := range directionsPerPool(txLogs) {
			poolDirections[poolID] = append(poolDirections[poolID], directions)
		}
	}

	for pool, directions := range poolDirections {
		if hasSandwichPattern(directions) {
			return fmt.Errorf("sandwich attack detected on pool: %s", pool.Hex())
		}
	}

	return nil
}

type swapDirections struct {
	token0To1 bool
	token1To0 bool
}

// directionsPerPool records each direction observed in one transaction.
// Swap counts do not measure the volume traded in either direction.
func directionsPerPool(txLogs []*types.Log) map[common.Address]swapDirections {
	directions := make(map[common.Address]swapDirections)
	for _, swap := range protocols.ParseSwapEvents(txLogs) {
		poolID := swap.PairID()
		d := directions[poolID]
		if swap.IsToken0To1() {
			d.token0To1 = true
		} else {
			d.token1To0 = true
		}
		directions[poolID] = d
	}
	return directions
}

// hasSandwichPattern checks if swap directions form a sandwich attack pattern.
func hasSandwichPattern(directions []swapDirections) bool {
	n := len(directions)
	if n < 3 {
		return false
	}

	// Look for Buy-Buy-Sell or Sell-Sell-Buy patterns
	for i := 0; i < n-2; i++ {
		for j := i + 1; j < n-1; j++ {
			for k := j + 1; k < n; k++ {
				if directions[i].token0To1 && directions[j].token0To1 && directions[k].token1To0 {
					return true
				}
				if directions[i].token1To0 && directions[j].token1To0 && directions[k].token0To1 {
					return true
				}
			}
		}
	}

	return false
}
