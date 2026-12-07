package tools

import (
	"math"
	"strings"
	"testing"
	"time"
)

func TestNewNetTradePlan(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		stop, balance, risk, target float64
		wantErr                     bool
	}{
		{"one percent", 98, 1000, 2, 1, false},
		{"two percent capped to cash", 99.9, 1000, 2, 2, false},
		{"risk above limit", 98, 1000, 3, 2, true},
		{"invalid stop", 100, 1000, 2, 2, true},
		{"non finite", 98, math.NaN(), 2, 2, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := newNetTradePlan(100, tc.stop, tc.balance, tc.risk, tc.target, .25, .25, .1)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			profit := (p.Target*(1-.0025) - p.Entry*(1+.0025+.001)) * p.Qty
			if math.Abs(profit-p.NetProfit) > 1e-8 {
				t.Fatalf("net profit=%v want %v", profit, p.NetProfit)
			}
			if p.EntryCost > tc.balance+1e-8 || p.NetLoss > tc.balance*tc.risk/100+1e-8 {
				t.Fatal("cash/risk limit exceeded")
			}
		})
	}
}

func TestRecentMarketEntrySignalsAtNextScan(t *testing.T) {
	const entryMinute = 60
	const trendMinute = 240
	const signalIndex = 25
	candles := make([]Candle, 31)
	for i := range candles {
		candles[i] = Candle{Timestamp: int64(i) * 3600, Open: 1500000, High: 1555863.04, Low: 1490000, Close: 1500000, Volume: 11}
	}
	breakout := &candles[signalIndex]
	breakout.Open, breakout.High, breakout.Low, breakout.Close, breakout.Volume = 1548290.48, 1622000, 1543000, 1603000, 26.35679018
	closeAt := breakout.Timestamp + 3600
	for _, tc := range []struct {
		name      string
		lastIndex int
		synthetic bool
		want      bool
	}{
		{"signal on latest candle is not historical", signalIndex, false, false},
		{"previous scan boundary included", signalIndex + 4, false, true},
		{"older signal excluded", signalIndex + 5, false, false},
		{"synthetic signal excluded", signalIndex + 4, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			breakout.Synthetic = tc.synthetic
			signals := recentMarketEntrySignals(candles[:tc.lastIndex+1], trendMinute, entryMinute)
			if !tc.want {
				if len(signals) != 0 {
					t.Fatalf("unexpected earlier signals: %+v", signals)
				}
				return
			}
			if len(signals) != 1 || signals[0].Signal != "BREAKOUT_BUY" || signals[0].ClosedAt != closeAt || signals[0].Close != breakout.Close {
				t.Fatalf("expected earlier breakout on close at %d, got %+v", closeAt, signals)
			}
		})
	}
	t.Run("reports both breakouts including the window boundary", func(t *testing.T) {
		breakout.Synthetic = false
		newer := &candles[signalIndex+2]
		newer.Open, newer.High, newer.Low, newer.Close, newer.Volume = 1610000, 1700000, 1605000, 1680000, 40
		newerCloseAt := newer.Timestamp + 3600
		signals := recentMarketEntrySignals(candles[:signalIndex+5], trendMinute, entryMinute)
		if len(signals) != 2 || signals[0].ClosedAt != newerCloseAt || signals[1].ClosedAt != closeAt {
			t.Fatalf("want both breakouts newest first, got %+v", signals)
		}
		row := &MarketTradeAnalysis{Symbol: "btc_thb", RecentEntrySignals: signals}
		summary := marketEntrySignalSummary([]*MarketTradeAnalysis{row})
		for _, timestamp := range []int64{newerCloseAt, closeAt} {
			want := "earlier BREAKOUT_BUY at " + time.Unix(timestamp, 0).UTC().Format(time.RFC3339) + " (review only); eligible now=false"
			if !strings.Contains(summary, want) {
				t.Fatalf("missing %q in summary: %s", want, summary)
			}
		}
	})
}
