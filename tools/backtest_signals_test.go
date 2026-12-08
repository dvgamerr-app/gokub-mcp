package tools

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"testing"
)

func TestBacktestSignalsChronologyAndCosts(t *testing.T) {
	for _, tc := range []struct {
		name          string
		fee, slippage float64
		futureOnly    bool
		wantTrades    int
	}{
		{"next-open entry and gap stop", 0, 0, false, 1},
		{"fees and adverse fills", .25, .1, false, 1},
		{"last candle cannot create earlier trades", 0, 0, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			candles := make([]Candle, 240)
			for i := range candles {
				candles[i] = Candle{Timestamp: int64(i) * 60, Open: 100, High: 101, Low: 99, Close: 100, Volume: 100}
			}
			index := 219
			if tc.futureOnly {
				index = 239
			}
			candles[index] = Candle{Timestamp: int64(index) * 60, Open: 104, High: 106, Low: 104, Close: 105, Volume: 200}
			if !tc.futureOnly {
				candles[220] = Candle{Timestamp: 220 * 60, Open: 105, High: 106, Low: 104, Close: 105, Volume: 100}
			}
			out, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
				"candles": candles, "resolution": 1, "as_of": 240 * 60, "folds": 1, "fee_percent": tc.fee, "slippage_percent": tc.slippage,
			})
			if err != nil {
				t.Fatal(err)
			}
			if out.Stats.Trades != tc.wantTrades {
				t.Fatalf("trades=%d want=%d", out.Stats.Trades, tc.wantTrades)
			}
			if tc.wantTrades == 0 {
				if out.Stats.WinRatePercent != nil || out.Stats.AverageNetReturnPercent != nil {
					t.Fatal("no trades must not imply measured accuracy")
				}
				return
			}
			trade := out.Trades[0]
			want := (100*(1-tc.slippage/100)*(1-tc.fee/100)/(105*(1+tc.slippage/100)*(1+tc.fee/100)) - 1) * 100
			if trade.EntryAt != 220*60 || trade.ExitAt != 222*60 || trade.Reason != "stop_gap" || math.Abs(trade.NetReturnPercent-want) > 1e-10 {
				t.Fatalf("unexpected execution: %+v want return=%v", trade, want)
			}
		})
	}
}

func TestBacktestExitUsesConservativeIntrabarOrder(t *testing.T) {
	for _, tc := range []struct {
		open, want float64
		reason     string
	}{
		{100, 95, "stop"},
		{110, 108, "target_gap"},
	} {
		price, reason := backtestExit(Candle{Open: tc.open, High: 110, Low: 90, Close: 105}, 95, 108)
		if price != tc.want || reason != tc.reason {
			t.Fatalf("exit at open %v: %v %s", tc.open, price, reason)
		}
	}
}

func TestBacktestRejectsFormingCandlesAndInvalidGrid(t *testing.T) {
	for _, resolution := range []int{1, 5} {
		candles := make([]Candle, 221)
		for i := range candles {
			candles[i] = Candle{Timestamp: int64(i) * 60, Open: 100, High: 101, Low: 99, Close: 100, Volume: 100}
		}
		if _, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{"candles": candles, "resolution": resolution, "as_of": 220 * 60, "folds": 1}); err == nil {
			t.Fatal("expected cutoff/grid error")
		}
	}
}

func TestBacktestDoesNotExitBeforeAnUnknownNoTradeTail(t *testing.T) {
	candles := make([]Candle, 240)
	for i := range candles {
		candles[i] = Candle{Timestamp: int64(i) * 60, Open: 100, High: 101, Low: 99, Close: 100, Volume: 100}
	}
	candles[219] = Candle{Timestamp: 219 * 60, Open: 104, High: 106, Low: 104, Close: 105, Volume: 200}
	for i := 220; i < 240; i++ {
		candles[i] = Candle{Timestamp: int64(i) * 60, Open: 105, High: 106, Low: 104, Close: 105, Volume: 100}
	}
	candles[239] = Candle{Timestamp: 239 * 60, Open: 105, High: 105, Low: 105, Close: 105, Synthetic: true}
	out, err := backtestSignals(context.Background(), candles, "breakout", "fixed_target", "", 1, .25, .1, 2, 60, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out.Complete || out.UnresolvedPositions != 1 || out.Stats.Trades != 0 || out.Folds[0].UnresolvedPositions != 1 {
		t.Fatalf("retrospective exit: %+v", out)
	}
}

func TestBacktestBTCSeptemberTrailingReplay(t *testing.T) {
	data, err := os.ReadFile("testdata/btc_thb_2026_09_hourly.json")
	if err != nil {
		t.Fatal(err)
	}
	var candles []Candle
	if err := json.Unmarshal(data, &candles); err != nil {
		t.Fatal(err)
	}
	fullHistory := candles
	candles = candles[:300]
	if _, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
		"candles": candles, "resolution": 60, "as_of": 1789837200, "folds": 1, "exit_mode": "unknown",
	}); err == nil {
		t.Fatal("expected invalid exit mode error")
	}
	for _, tc := range []struct {
		mode       string
		exitAt     int64
		wantReturn float64
		wantTrades int
	}{
		{"fixed_target", 1789722000, 1.1861255658659031, 1},
		{"atr_trailing", 1789743600, 2.3741802511652477, 1},
		{"bearish_signal", 1789657200, -0.9502464602292204, 2},
	} {
		mode := tc.mode
		out, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
			"candles": candles, "strategy": "ema_crossover", "exit_mode": mode,
			"resolution": 60, "as_of": 1789837200, "folds": 1,
		})
		if err != nil {
			t.Fatal(err)
		}
		if out.ExitMode != mode || !out.Complete || len(out.Trades) != tc.wantTrades || out.Trades[0].EntryAt != 1789653600 {
			t.Fatalf("unexpected replay: %+v", out)
		}
		trade := out.Trades[0]
		if trade.ExitAt != tc.exitAt || math.Abs(trade.NetReturnPercent-tc.wantReturn) > 1e-9 {
			t.Fatalf("%s replay: %+v", mode, trade)
		}
		if mode == "atr_trailing" && (trade.Target != 0 || trade.FinalStop <= trade.Stop || trade.Reason != "stop") {
			t.Fatalf("trailing exit: %+v", trade)
		}
		if mode == "bearish_signal" {
			last := out.Trades[1]
			if trade.Reason != "bearish_signal" || last.EntryAt != 1789660800 || last.Reason != "end_of_fold" || math.Abs(last.NetReturnPercent-5.81522046656473) > 1e-9 {
				t.Fatalf("signal replay: %+v", out.Trades)
			}
		}
	}
	out, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
		"candles": fullHistory, "strategy": "ema_crossover", "exit_mode": "bearish_signal",
		"resolution": 60, "as_of": 1790182800, "folds": 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Trades) != 2 || out.Trades[1].Reason != "end_of_fold" || math.Abs(out.Trades[1].NetReturnPercent-9.389049816972683) > 1e-9 {
		t.Fatalf("extended signal replay: %+v", out.Trades)
	}
}

func TestBacktestBearishSignalWaitsForTradableOpen(t *testing.T) {
	data, err := os.ReadFile("testdata/btc_thb_2026_09_hourly.json")
	if err != nil {
		t.Fatal(err)
	}
	var history []Candle
	if err := json.Unmarshal(data, &history); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name       string
		synthetic  bool
		gap        bool
		wantAt     int64
		wantReason string
	}{
		{"signal precedes intrabar stop", false, false, 1789657200, "bearish_signal"},
		{"wait through synthetic bar", true, false, 1789660800, "bearish_signal"},
		{"stop gap takes priority", false, true, 1789660800, "stop_gap"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			candles := append([]Candle(nil), history[:253]...)
			if tc.synthetic {
				price := candles[249].Close
				candles[250] = Candle{Timestamp: 1789657200, Open: price, High: price, Low: price, Close: price, Synthetic: true}
			} else if tc.gap {
				candles[250].Open = 2500000
				candles[250].Low = 2490000
			} else {
				candles[250].Low = 2490000
			}
			out, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
				"candles": candles, "resolution": 60, "as_of": candles[252].Timestamp + 3600, "folds": 1, "strategy": "ema_crossover", "exit_mode": "bearish_signal",
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(out.Trades) == 0 || out.Trades[0].ExitAt != tc.wantAt || out.Trades[0].Reason != tc.wantReason {
				t.Fatalf("execution: %+v", out.Trades)
			}
			if out.Trades[0].Target != 0 || out.Trades[0].FinalStop != out.Trades[0].Stop {
				t.Fatalf("initial protection changed: %+v", out.Trades[0])
			}
		})
	}
}

func TestBacktestTrailingUsesPriorClosedBarAndInitialRisk(t *testing.T) {
	for _, tc := range []struct {
		name          string
		nextOpen      float64
		syntheticTail bool
		wantReason    string
	}{
		{"intrabar stop", 119, false, "stop"},
		{"gap stop", 100, false, "stop_gap"},
		{"unknown tail", 119, true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			candles := make([]Candle, 222)
			for i := range candles {
				candles[i] = Candle{Timestamp: int64(i) * 60, Open: 100, High: 101, Low: 99, Close: 100, Volume: 100}
			}
			candles[219] = Candle{Timestamp: 219 * 60, Open: 104, High: 106, Low: 104, Close: 105, Volume: 200}
			candles[220] = Candle{Timestamp: 220 * 60, Open: 105, High: 120, Low: 104, Close: 119, Volume: 100}
			candles[221] = Candle{Timestamp: 221 * 60, Open: tc.nextOpen, High: 120, Low: 99, Close: 119, Volume: 100}
			if tc.syntheticTail {
				candles[221] = Candle{Timestamp: 221 * 60, Open: 119, High: 119, Low: 119, Close: 119, Synthetic: true}
			}
			out, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
				"candles": candles, "resolution": 1, "as_of": 222 * 60, "folds": 1, "exit_mode": "atr_trailing",
			})
			if err != nil {
				t.Fatal(err)
			}
			if tc.syntheticTail {
				if out.Complete || out.UnresolvedPositions != 1 || len(out.Trades) != 0 {
					t.Fatalf("unresolved: %+v", out)
				}
				return
			}
			if len(out.Trades) != 1 {
				t.Fatalf("trades: %+v", out.Trades)
			}
			trade := out.Trades[0]
			if trade.ExitAt != 222*60 || trade.Reason != tc.wantReason || trade.FinalStop <= trade.Stop || trade.Target != 0 {
				t.Fatalf("noncausal trailing: %+v", trade)
			}
			stopReturn := (trade.Stop*.999*.9975/(trade.Entry*1.0025) - 1) * 100
			if math.Abs(trade.NetR-trade.NetReturnPercent/-stopReturn) > 1e-10 {
				t.Fatalf("changed initial risk: %+v", trade)
			}
		})
	}
}

func TestBacktestMetricsIncludeCostsRiskAndSampleUncertainty(t *testing.T) {
	out := summarizeBacktest([]BacktestTrade{{NetReturnPercent: 10, NetR: 2}, {NetReturnPercent: -5, NetR: -1}})
	if out.ProfitFactor == nil || *out.ProfitFactor != 2 || out.AverageNetR == nil || *out.AverageNetR != .5 || math.Abs(*out.ClosedTradeCompoundedReturnPercent-4.5) > 1e-10 || math.Abs(*out.MaxClosedTradeDrawdownPercent-5) > 1e-10 {
		t.Fatalf("metrics: %+v", out)
	}
	if out.WinRateLower95 == nil || *out.WinRateLower95 >= 50 || *out.WinRateUpper95 <= 50 {
		t.Fatal("small sample must have a wide uncertainty interval")
	}
	for _, strategy := range []string{"macd_cross", "supertrend_flip", "bollinger_breakout", "ema_crossover"} {
		if !validBacktestStrategy(strategy) {
			t.Fatalf("missing strategy: %s", strategy)
		}
	}
}

func TestBacktestScaledTrailingPartialAndGap(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		gap, synthetic, breakEven bool
	}{
		{"half sale then trailing", false, false, false},
		{"gap before half sale", true, false, false},
		{"half sale waits through synthetic", false, true, false},
		{"fee-aware break even is not a loss", false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			candles := make([]Candle, 223)
			for i := range candles {
				candles[i] = Candle{Timestamp: int64(i) * 60, Open: 100, High: 101, Low: 99, Close: 100, Volume: 100}
			}
			candles[219] = Candle{Timestamp: 219 * 60, Open: 104, High: 106, Low: 104, Close: 105, Volume: 200}
			candles[220] = Candle{Timestamp: 220 * 60, Open: 105, High: 121, Low: 104, Close: 120, Volume: 100}
			candles[221] = Candle{Timestamp: 221 * 60, Open: 120, High: 122, Low: 119, Close: 121, Volume: 100}
			candles[222] = Candle{Timestamp: 222 * 60, Open: 121, High: 122, Low: 119, Close: 121, Volume: 100}
			if tc.breakEven {
				candles[220].Close = 111
				candles[221] = Candle{Timestamp: 221 * 60, Open: 110, High: 111, Low: 100, Close: 110, Volume: 100}
			}
			if tc.gap {
				candles[221] = Candle{Timestamp: 221 * 60, Open: 90, High: 91, Low: 89, Close: 90, Volume: 100}
			}
			if tc.synthetic {
				candles[221] = Candle{Timestamp: 221 * 60, Open: 120, High: 120, Low: 120, Close: 120, Synthetic: true}
			}
			out, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
				"candles": candles, "resolution": 1, "as_of": 223 * 60, "folds": 1, "exit_mode": "scaled_trailing",
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(out.Trades) != 1 {
				t.Fatalf("trades: %+v", out)
			}
			trade := out.Trades[0]
			breakEven := trade.Entry * 1.0025 / (.999 * .9975)
			if trade.FinalStop < breakEven || trade.Target != 0 {
				t.Fatalf("missing break-even protection: %+v", trade)
			}
			if tc.breakEven {
				if trade.PartialExit != nil || trade.Reason != "stop" || trade.NetReturnPercent != 0 || trade.NetR != 0 {
					t.Fatalf("break-even must be neutral: %+v", trade)
				}
				return
			}
			if tc.gap {
				if trade.PartialExit != nil || trade.Reason != "stop_gap" || trade.NetReturnPercent >= 0 {
					t.Fatalf("gap: %+v", trade)
				}
				return
			}
			wantAt := int64(221 * 60)
			if tc.synthetic {
				wantAt = 222 * 60
			}
			partial := trade.PartialExit
			if partial == nil || partial.At != wantAt || partial.Fraction != .5 {
				t.Fatalf("half sale: %+v", trade)
			}
			want := (.5*partial.Price+.5*trade.Exit)*.9975/(trade.Entry*1.0025)*100 - 100
			if math.Abs(trade.NetReturnPercent-want) > 1e-9 {
				t.Fatalf("weighted return: %+v want %v", trade, want)
			}
		})
	}
}

func TestBacktestBearishSignalsThroughSeptember20(t *testing.T) {
	data, err := os.ReadFile("testdata/btc_thb_2026_09_hourly.json")
	if err != nil {
		t.Fatal(err)
	}
	var candles []Candle
	if err := json.Unmarshal(data, &candles); err != nil {
		t.Fatal(err)
	}
	cutoff := int64(1789923600)
	end := 0
	for end < len(candles) && candles[end].Timestamp+3600 <= cutoff {
		end++
	}
	candles = candles[:end]
	hybrid, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
		"candles": candles, "resolution": 60, "as_of": cutoff, "folds": 1, "strategy": "ema_crossover", "exit_mode": "bearish_signal", "exit_signal": "macd_cross",
	})
	if err != nil {
		t.Fatal(err)
	}
	if hybrid.ExitSignal != "macd_cross" || len(hybrid.Trades) != 2 || hybrid.Trades[1].EntryAt != 1789660800 || hybrid.Trades[1].ExitAt != 1789790400 || hybrid.Trades[1].Reason != "bearish_signal" || math.Abs(hybrid.Trades[1].NetReturnPercent-5.014989060754926) > 1e-9 {
		t.Fatalf("EMA entry/MACD exit: %+v", hybrid)
	}
	bollinger, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
		"candles": candles, "resolution": 60, "as_of": cutoff, "folds": 1, "strategy": "bollinger_breakout", "exit_mode": "bearish_signal", "exit_signal": "macd_cross",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(bollinger.Trades) != 3 || !bollinger.Complete {
		t.Fatalf("Bollinger entry/MACD exit: %+v", bollinger)
	}
	trade := bollinger.Trades[0]
	if trade.EntryAt != 1789588800 || trade.ExitAt != 1789646400 || trade.Reason != "bearish_signal" || trade.Stop != trade.FinalStop || trade.Target != 0 {
		t.Fatalf("must honor September 17 bearish signal before September 19: %+v", trade)
	}
	wantReturn := (2540481.3756*.9975/(2540407.6898199995*1.0025) - 1) * 100
	if math.Abs(trade.NetReturnPercent-wantReturn) > 1e-9 || math.Abs(trade.NetReturnPercent-(-0.495867034387687)) > 1e-9 {
		t.Fatalf("fee-aware September 17 early exit: %+v", trade)
	}
	for _, tc := range []struct {
		strategy  string
		bearishAt int64
		signals   int
	}{
		{"ema_crossover", 0, 0},
		{"macd_cross", 1789790400, 1},
		{"supertrend_flip", 1789873200, 1},
		{"bollinger_breakout", 1789873200, 1},
	} {
		strategy := tc.strategy
		out, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
			"candles": candles, "resolution": 60, "as_of": cutoff, "folds": 1, "strategy": strategy, "exit_mode": "bearish_signal",
		})
		if err != nil {
			t.Fatal(err)
		}
		if out.ExitSignal != strategy {
			t.Fatalf("wrong exit signal: %+v", out)
		}
		signals := 0
		for i := 220; i < len(candles); i++ {
			if candles[i].Timestamp >= 1789750800 && chartExitSignal(candles[:i+1], strategy) {
				signals++
				if candles[i].Timestamp+3600 != tc.bearishAt {
					t.Fatalf("%s unexpected confirmation: %d", strategy, candles[i].Timestamp+3600)
				}
			}
		}
		if signals != tc.signals {
			t.Fatalf("%s bearish confirmations=%d want %d", strategy, signals, tc.signals)
		}
	}
	for _, signal := range []string{"breakout", "pullback", "trend_confirmation", "unknown"} {
		if _, err := analysisCall[BacktestOutput](context.Background(), BacktestSignalsHandler, map[string]any{
			"candles": candles, "resolution": 60, "as_of": cutoff, "folds": 1, "exit_mode": "bearish_signal", "exit_signal": signal,
		}); err == nil {
			t.Fatalf("accepted invalid exit signal %s", signal)
		}
	}
}
