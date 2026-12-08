package tools

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"testing"
)

func TestLowRiskBacktestProfile(t *testing.T) {
	for _, tc := range []struct {
		name                                            string
		down, wrongSymbol, wrongResolution, futureDaily bool
		wantError                                       bool
	}{
		{"uptrend sizing and staged exits", false, false, false, false, false},
		{"downtrend stays cash", true, false, false, false, false},
		{"reject non BTC", false, true, false, false, true},
		{"reject hourly entry", false, false, true, false, true},
		{"reject unclosed daily bar", false, false, false, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			daily := make([]Candle, 230)
			for i := range daily {
				factor := 1.01
				if tc.down {
					factor = .99
				}
				close := 100 * math.Pow(factor, float64(i))
				daily[i] = Candle{Timestamp: int64(i) * 86400, Open: close, High: close * 1.015, Low: close * .985, Close: close, Volume: 100}
			}
			cutoff := int64(230*86400 + 12*3600)
			candles := make([]Candle, 223)
			base := daily[229].Close
			for i := range candles {
				candles[i] = Candle{Timestamp: cutoff - int64(223-i)*14400, Open: base, High: base * 1.01, Low: base * .99, Close: base, Volume: 100}
			}
			candles[219].Open, candles[219].High, candles[219].Low, candles[219].Close, candles[219].Volume = base*1.04, base*1.06, base*1.04, base*1.05, 200
			candles[220].Open, candles[220].High, candles[220].Low, candles[220].Close = base*1.05, base*1.21, base*1.04, base*1.2
			for i := 221; i < 223; i++ {
				candles[i].Open, candles[i].High, candles[i].Low, candles[i].Close = base*1.2, base*1.22, base*1.19, base*1.21
			}
			args := map[string]any{"candles": candles, "resolution": 240, "as_of": cutoff, "profile": "low_risk", "symbol": "btc_thb", "initial_equity_thb": 100000, "daily_candles": daily}
			if tc.wrongSymbol {
				args["symbol"] = "eth_thb"
			}
			if tc.wrongResolution {
				args["resolution"] = 60
			}
			if tc.futureDaily {
				daily[229].Timestamp = cutoff
			}
			out, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, args)
			if tc.wantError {
				if err == nil {
					t.Fatal("expected profile input error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if out.Profile != "low_risk" || out.Portfolio == nil || out.ExitMode != "scaled_trailing" {
				t.Fatalf("profile not applied: %+v", out)
			}
			if tc.down {
				if len(out.Trades) != 0 || out.Portfolio.ClosedEquity != 100000 {
					t.Fatalf("downtrend must stay cash: %+v", out)
				}
				return
			}
			if len(out.Trades) != 1 {
				t.Fatalf("expected admitted breakout: %+v", out)
			}
			trade := out.Trades[0]
			if trade.PartialExit == nil || trade.AllocationPercent <= 0 || trade.AllocationPercent > 40 {
				t.Fatalf("invalid allocation/partial: %+v", trade)
			}
			riskFraction := 1 - trade.Stop*.999*.9975/(trade.Entry*1.0025)
			if trade.AllocationPercent*riskFraction > 1+1e-10 {
				t.Fatalf("planned risk exceeds 1%%: %+v", trade)
			}
			wantEquity := 100000 * (1 + trade.AllocationPercent/100*trade.NetReturnPercent/100)
			if math.Abs(out.Portfolio.ClosedEquity-wantEquity) > 1e-8 {
				t.Fatalf("portfolio must use actual allocation: %+v", out.Portfolio)
			}
		})
	}
}

func TestLowRiskBTCReplay(t *testing.T) {
	data, err := os.ReadFile("testdata/btc_thb_2026_09_low_risk.json")
	if err != nil {
		t.Fatal(err)
	}
	var args map[string]any
	if err := json.Unmarshal(data, &args); err != nil {
		t.Fatal(err)
	}
	args["profile"], args["symbol"], args["resolution"], args["as_of"], args["initial_equity_thb"] = "low_risk", "btc_thb", 240, 1789923600, 100000
	out, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, args)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Complete || out.Profile != "low_risk" || len(out.Trades) != 0 || out.Portfolio == nil || out.Portfolio.ClosedEquity != 100000 || out.Portfolio.RejectedEntries["regime_uptrend"] != 1 {
		t.Fatalf("BTC replay must hold cash when daily regime fails: %+v", out)
	}
}

func TestLowRiskRiskBudgetAndDailyLossLimit(t *testing.T) {
	p := &lowRiskBacktest{equity: 100000, initialEquity: 100000, peak: 100000}
	for _, stop := range []float64{50, 99} {
		allocation, err := p.allocation(100, stop, .25, .1)
		if err != nil {
			t.Fatal(err)
		}
		risk := 1 - stop*.999*.9975/(100*1.0025)
		if allocation > .4 || allocation*risk > .01+1e-12 {
			t.Fatalf("risk/cash budget: %v %v", allocation, risk)
		}
	}
	day := int64(200 * 86400)
	for range 3 {
		p.close(BacktestTrade{ExitAt: day, AllocationPercent: 40, NetReturnPercent: -2})
	}
	if p.permits(nil, day) || p.rejections["daily_loss_limit"] != 1 {
		t.Fatal("must stop after three daily losses before checking candles")
	}
	if p.losses != 3 || p.equity >= 100000 || p.drawdown <= 0 {
		t.Fatalf("loss state: %+v", p)
	}
	if p.permits(nil, day+86400) || p.losses != 0 || p.rejections["daily_warmup"] != 1 {
		t.Fatal("new Bangkok day resets session loss count, not data guards")
	}
}

func TestHighRiskBTCReplay(t *testing.T) {
	data, err := os.ReadFile("testdata/btc_thb_2026_09_low_risk.json")
	if err != nil {
		t.Fatal(err)
	}
	var higher map[string][]Candle
	if err := json.Unmarshal(data, &higher); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile("testdata/btc_thb_2026_09_hourly.json")
	if err != nil {
		t.Fatal(err)
	}
	var hourly []Candle
	if err := json.Unmarshal(data, &hourly); err != nil {
		t.Fatal(err)
	}
	cutoff := int64(1789837200)
	start, end := 0, 0
	for end < len(hourly) && hourly[end].Timestamp+3600 <= cutoff {
		if hourly[end].Timestamp == 1789578000 {
			start = end - 220
		}
		end++
	}
	hourly = hourly[start:end]
	for key, bars := range higher {
		interval := int64(14400)
		if key == "daily_candles" {
			interval = 86400
		}
		i := 0
		for i < len(bars) && bars[i].Timestamp+interval <= cutoff {
			i++
		}
		higher[key] = bars[:i]
	}
	for _, strategy := range []string{"breakout", "pullback", "macd_cross", "supertrend_flip", "bollinger_breakout", "ema_crossover"} {
		out, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
			"profile": "high_risk", "symbol": "btc_thb", "resolution": 60, "strategy": strategy, "as_of": cutoff, "initial_equity_thb": 100000,
			"candles": hourly, "daily_candles": higher["daily_candles"], "trend_candles": higher["candles"],
		})
		if err != nil {
			t.Fatal(err)
		}
		if !out.Complete || out.Profile != "high_risk" || out.Portfolio == nil || out.Portfolio.RiskLimitPercent != 3 || out.Portfolio.CashReservePercent != 0 || len(out.Trades) != 0 || out.Portfolio.ClosedEquity != 100000 {
			t.Fatalf("high risk %s replay: %+v", strategy, out)
		}
		if len(out.Portfolio.RejectedEntries) == 0 {
			t.Fatalf("must explain rejected high-risk signals: %s", strategy)
		}
	}
	out, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
		"profile": "high_risk", "symbol": "btc_thb", "resolution": 60, "strategy": "trend_confirmation", "as_of": cutoff, "initial_equity_thb": 100000,
		"exit_mode": "scaled_trailing",
		"candles":   hourly, "daily_candles": higher["daily_candles"], "trend_candles": higher["candles"],
	})
	if err != nil {
		t.Fatal(err)
	}
	if !out.Complete || len(out.Trades) != 1 || out.Portfolio == nil || math.Abs(out.Portfolio.ClosedEquity-101950.99685199531) > 1e-7 {
		t.Fatalf("trend confirmation replay: %+v", out)
	}
	held, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
		"profile": "high_risk", "symbol": "btc_thb", "resolution": 60, "as_of": cutoff, "initial_equity_thb": 100000,
		"candles": hourly, "daily_candles": higher["daily_candles"], "trend_candles": higher["candles"],
	})
	if err != nil {
		t.Fatal(err)
	}
	if held.Strategy != "trend_confirmation" || held.ExitMode != "trend_hold" || held.ExitSignal != "macd_cross" || !held.Complete || len(held.Trades) != 1 || math.Abs(held.Portfolio.ClosedEquity-103809.39511565019) > 1e-7 {
		t.Fatalf("hold replay: %+v", held)
	}
	trade := held.Trades[0]
	if trade.EntrySignal != "4h_ema50_reclaim" || trade.EntrySignalAt != 1789707600 || trade.EntryAt != 1789714800 || trade.ExitAt != 1789790400 || trade.Reason != "bearish_signal" || trade.FinalStop != trade.Stop || trade.PartialExit != nil {
		t.Fatalf("auditable reclaim trade: %+v", trade)
	}
	for _, tc := range []struct{ slippage, equity float64 }{{.2, 103601.98332238855}, {.3, 103394.98511196497}} {
		slippage := tc.slippage
		stress, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
			"profile": "high_risk", "symbol": "btc_thb", "resolution": 60, "strategy": "trend_confirmation", "as_of": cutoff, "initial_equity_thb": 100000, "slippage_percent": slippage,
			"candles": hourly, "daily_candles": higher["daily_candles"], "trend_candles": higher["candles"],
		})
		if err != nil {
			t.Fatal(err)
		}
		if !stress.Complete || len(stress.Trades) != 1 || math.Abs(stress.Portfolio.ClosedEquity-tc.equity) > 1e-7 {
			t.Fatalf("hold slippage %.1f: %+v", slippage, stress)
		}
	}
	stoppedCandles := append([]Candle(nil), hourly...)
	entryIndex := -1
	for i, bar := range stoppedCandles {
		if bar.Timestamp == trade.EntryAt {
			entryIndex = i
			break
		}
	}
	if entryIndex < 0 {
		t.Fatal("missing entry candle")
	}
	stoppedCandles[entryIndex].Low = trade.Stop * .99
	stoppedCandles[entryIndex].Volume = 100
	stoppedCandles[entryIndex].Open = stoppedCandles[entryIndex-1].Close
	stoppedCandles[entryIndex].Close = stoppedCandles[entryIndex].Open + 100
	nextAt := stoppedCandles[entryIndex+1].Timestamp
	probe := &lowRiskBacktest{high: true, equity: 100000, daily: higher["daily_candles"], trend: higher["candles"]}
	if !probe.permits(stoppedCandles[:entryIndex+1], nextAt) || !chartSupportsLong(stoppedCandles[:entryIndex+1], "macd_cross") || probe.trendReclaim(stoppedCandles[:entryIndex+1], nextAt) != trade.EntrySignalAt {
		t.Fatalf("fixture must offer a second valid confirmation of the same 4H event: rejections=%+v event=%d", probe.rejections, probe.trendReclaim(stoppedCandles[:entryIndex+1], nextAt))
	}
	stopped, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
		"profile": "high_risk", "symbol": "btc_thb", "resolution": 60, "strategy": "trend_confirmation", "as_of": cutoff, "initial_equity_thb": 100000,
		"candles": stoppedCandles, "daily_candles": higher["daily_candles"], "trend_candles": higher["candles"],
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(stopped.Trades) != 1 || stopped.Trades[0].Reason != "stop" || stopped.Trades[0].NetReturnPercent >= 0 {
		t.Fatalf("same reclaim must not re-enter after stop: %+v", stopped)
	}
}

func TestHighRiskReclaimTiming(t *testing.T) {
	data, err := os.ReadFile("testdata/btc_thb_2026_09_low_risk.json")
	if err != nil {
		t.Fatal(err)
	}
	var higher map[string][]Candle
	if err := json.Unmarshal(data, &higher); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile("testdata/btc_thb_2026_09_hourly.json")
	if err != nil {
		t.Fatal(err)
	}
	var hourly []Candle
	if err := json.Unmarshal(data, &hourly); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name            string
		at, want        int64
		synthetic, doji bool
	}{
		{"forming 4H event unavailable", 1789704000, 0, false, false},
		{"closed event and hourly confirmation", 1789714800, 1789707600, false, false},
		{"event expires on next 4H close", 1789722000, 0, false, false},
		{"synthetic event cannot signal", 1789714800, 0, true, false},
		{"hourly confirmation required", 1789714800, 0, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			trend := append([]Candle(nil), higher["candles"]...)
			if tc.synthetic {
				for i, bar := range trend {
					if bar.Timestamp+14400 == 1789707600 {
						trend[i].Synthetic = true
					}
				}
			}
			end := 0
			for end < len(hourly) && hourly[end].Timestamp < tc.at {
				end++
			}
			history := append([]Candle(nil), hourly[:end]...)
			if tc.doji {
				history[len(history)-1].Open = history[len(history)-1].Close
			}
			p := &lowRiskBacktest{trend: trend}
			if got := p.trendReclaim(history, tc.at); got != tc.want {
				t.Fatalf("reclaim timestamp %d want %d", got, tc.want)
			}
		})
	}
}

func TestHighRiskTrendHoldNeighborReplay(t *testing.T) {
	data, err := os.ReadFile("testdata/btc_thb_2026_09_low_risk.json")
	if err != nil {
		t.Fatal(err)
	}
	var higher, extension map[string][]Candle
	if err := json.Unmarshal(data, &higher); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile("testdata/btc_thb_2026_09_hold_extension.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &extension); err != nil {
		t.Fatal(err)
	}
	for key, bars := range extension {
		higher[key] = append(higher[key], bars...)
	}
	data, err = os.ReadFile("testdata/btc_thb_2026_09_hourly.json")
	if err != nil {
		t.Fatal(err)
	}
	var hourly []Candle
	if err := json.Unmarshal(data, &hourly); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		startAt        int64
		equity, legacy float64
	}{{1789578000, 103809.39511565019, 101950.99685199531}, {1789837200, 100000, 100000}} {
		startAt := tc.startAt
		start := 0
		for i, bar := range hourly {
			if bar.Timestamp == startAt {
				start = i - 220
				break
			}
		}
		for _, mode := range []string{"scaled_trailing", "trend_hold"} {
			out, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
				"profile": "high_risk", "symbol": "btc_thb", "resolution": 60, "strategy": "trend_confirmation", "as_of": 1790182800, "initial_equity_thb": 100000,
				"exit_mode": mode,
				"candles":   hourly[start:], "daily_candles": higher["daily_candles"], "trend_candles": higher["candles"],
			})
			if err != nil {
				t.Fatal(err)
			}
			if !out.Complete || out.Portfolio == nil {
				t.Fatalf("incomplete neighbor %s: %+v", mode, out)
			}
			if mode == "trend_hold" && math.Abs(out.Portfolio.ClosedEquity-tc.equity) > 1e-7 {
				t.Fatalf("corrected neighbor replay: %+v", out.Portfolio)
			}
			if mode == "scaled_trailing" && math.Abs(out.Portfolio.ClosedEquity-tc.legacy) > 1e-7 {
				t.Fatalf("corrected scaled replay: %+v", out.Portfolio)
			}
			if startAt == 1789837200 && len(out.Trades) != 0 {
				t.Fatalf("no new 4H reclaim in neighboring window: %+v", out.Trades)
			}
			if startAt == 1789578000 && len(out.Trades) != 1 {
				t.Fatalf("one reclaim event must not create repeated entries: %+v", out.Trades)
			}
			for _, trade := range out.Trades {
				if trade.EntrySignal != "4h_ema50_reclaim" || trade.EntrySignalAt != 1789707600 || trade.EntryAt != 1789714800 {
					t.Fatalf("signal-backed entry: %+v", trade)
				}
				if trade.EntryAt == 1789948800 {
					t.Fatal("volume-only September 21 07:00 entry must not recur")
				}
				risk := 1 - trade.Stop*.999*.9975/(trade.Entry*1.0025)
				if trade.AllocationPercent > 100 || trade.AllocationPercent*risk > 3+1e-9 {
					t.Fatalf("planned risk cap: %+v", trade)
				}
			}
		}
	}
}

func TestHighRiskAdmittedBreakoutAndProfit(t *testing.T) {
	cutoff := int64(230*86400 + 12*3600)
	daily := make([]Candle, 230)
	for i := range daily {
		price := 100000 * math.Pow(1.01, float64(i))
		daily[i] = Candle{Timestamp: int64(i) * 86400, Open: price, High: price * 1.015, Low: price * .985, Close: price, Volume: 100}
	}
	trend := make([]Candle, 300)
	for i := range trend {
		price := 100000 * math.Pow(1.001, float64(i))
		trend[i] = Candle{Timestamp: cutoff - int64(300-i)*14400, Open: price, High: price * 1.01, Low: price * .99, Close: price, Volume: 100}
	}
	base := trend[len(trend)-1].Close
	hourly := make([]Candle, 223)
	for i := range hourly {
		price := base * .998
		if i%2 == 0 {
			price = base * 1.002
		}
		hourly[i] = Candle{Timestamp: cutoff - int64(223-i)*3600, Open: base, High: base * 1.003, Low: base * .997, Close: price, Volume: 100}
	}
	hourly[219].Open, hourly[219].High, hourly[219].Low, hourly[219].Close, hourly[219].Volume = base*1.003, base*1.005, base*1.002, base*1.004, 200
	hourly[220].Open, hourly[220].High, hourly[220].Low, hourly[220].Close = base*1.004, base*1.09, base*1.003, base*1.08
	for i := 221; i < 223; i++ {
		hourly[i].Open, hourly[i].High, hourly[i].Low, hourly[i].Close = base*1.08, base*1.09, base*1.07, base*1.08
	}
	out, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
		"profile": "high_risk", "symbol": "btc_thb", "resolution": 60, "strategy": "breakout", "as_of": cutoff, "initial_equity_thb": 100000, "candles": hourly, "daily_candles": daily, "trend_candles": trend,
		"exit_mode": "scaled_trailing",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Trades) != 1 || out.Trades[0].Reason != "net_3r" || out.Trades[0].PartialExit == nil || out.Portfolio.ClosedReturnPercent <= 0 {
		t.Fatalf("admitted breakout management: %+v", out)
	}
	trade := out.Trades[0]
	if trade.AllocationPercent > 100 || trade.AllocationPercent*(1-trade.Stop*.999*.9975/(trade.Entry*1.0025)) > 3+1e-9 {
		t.Fatalf("high risk budget: %+v", trade)
	}
	hourly[220].Low = base * .9
	stopped, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
		"profile": "high_risk", "symbol": "btc_thb", "resolution": 60, "strategy": "breakout", "as_of": cutoff, "initial_equity_thb": 100000, "candles": hourly, "daily_candles": daily, "trend_candles": trend,
		"exit_mode": "scaled_trailing",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(stopped.Trades) != 1 || stopped.Trades[0].PartialExit != nil || stopped.Trades[0].Reason != "stop" || stopped.Trades[0].NetReturnPercent >= 0 {
		t.Fatalf("stop must beat half-target on ambiguous bar: %+v", stopped)
	}
	heldStop, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
		"profile": "high_risk", "symbol": "btc_thb", "resolution": 60, "strategy": "breakout", "as_of": cutoff, "initial_equity_thb": 100000, "candles": hourly, "daily_candles": daily, "trend_candles": trend,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(heldStop.Trades) != 1 || heldStop.Trades[0].Reason != "stop" || heldStop.Trades[0].PartialExit != nil || heldStop.Trades[0].FinalStop != heldStop.Trades[0].Stop || heldStop.Trades[0].NetReturnPercent >= 0 {
		t.Fatalf("trend hold must preserve emergency stop: %+v", heldStop)
	}
	hourly[219].Open, hourly[219].High, hourly[219].Low, hourly[219].Close = base, base*1.003, base*.997, base*1.002
	gate := &lowRiskBacktest{high: true, equity: 100000, daily: daily, trend: trend}
	if !gate.permits(hourly[:220], hourly[220].Timestamp) {
		t.Fatalf("fixture must pass risk filters: %+v", gate.rejections)
	}
	volumeOnly, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
		"profile": "high_risk", "symbol": "btc_thb", "resolution": 60, "strategy": "trend_confirmation", "as_of": cutoff, "initial_equity_thb": 100000, "candles": hourly, "daily_candles": daily, "trend_candles": trend,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(volumeOnly.Trades) != 0 || volumeOnly.Portfolio.ClosedEquity != 100000 {
		t.Fatalf("volume recovery without new signal must not enter: %+v", volumeOnly)
	}
	p := &lowRiskBacktest{high: true, equity: 100000, initialEquity: 100000, peak: 100000}
	for range 2 {
		p.close(BacktestTrade{ExitAt: cutoff, AllocationPercent: 100, NetReturnPercent: -2})
	}
	if p.permits(nil, cutoff) || p.rejections["daily_loss_limit"] != 1 {
		t.Fatal("high risk must stop after two daily losses")
	}
}
