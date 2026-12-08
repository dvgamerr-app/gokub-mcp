package tools

import (
	"context"
	"fmt"
	"math"
	"time"

	mcp "github.com/dvgamerr-app/gokub-mcp/internal/mcpcompat"
	"github.com/dvgamerr-app/gokub-mcp/utils"
)

type BacktestTrade struct {
	EntrySignal       string               `json:"entry_signal,omitempty"`
	EntrySignalAt     int64                `json:"entry_signal_at,omitempty"`
	EntryAt           int64                `json:"entry_at"`
	ExitAt            int64                `json:"exit_at"`
	Entry             float64              `json:"entry"`
	Exit              float64              `json:"exit"`
	NetReturnPercent  float64              `json:"net_return_percent"`
	NetR              float64              `json:"net_r"`
	Stop              float64              `json:"stop"`
	FinalStop         float64              `json:"final_stop"`
	Target            float64              `json:"target"`
	Reason            string               `json:"reason"`
	PartialExit       *BacktestPartialExit `json:"partial_exit,omitempty"`
	AllocationPercent float64              `json:"allocation_percent,omitempty"`
}

type BacktestPartialExit struct {
	At       int64   `json:"at"`
	Price    float64 `json:"price"`
	Fraction float64 `json:"fraction"`
}

type BacktestStats struct {
	Trades                             int      `json:"trades"`
	Wins                               int      `json:"wins"`
	WinRatePercent                     *float64 `json:"win_rate_percent"`
	AverageNetReturnPercent            *float64 `json:"average_net_return_percent"`
	ProfitFactor                       *float64 `json:"profit_factor_equal_notional"`
	AverageNetR                        *float64 `json:"average_net_r"`
	WinRateLower95                     *float64 `json:"win_rate_lower_95_percent"`
	WinRateUpper95                     *float64 `json:"win_rate_upper_95_percent"`
	ClosedTradeCompoundedReturnPercent *float64 `json:"closed_trade_compounded_return_percent"`
	MaxClosedTradeDrawdownPercent      *float64 `json:"max_closed_trade_drawdown_percent"`
}

type BacktestFold struct {
	StartAt             int64         `json:"start_at"`
	EndAt               int64         `json:"end_at"`
	Stats               BacktestStats `json:"stats"`
	UnresolvedPositions int           `json:"unresolved_positions"`
}

type BacktestOutput struct {
	Profile             string             `json:"profile,omitempty"`
	Portfolio           *BacktestPortfolio `json:"portfolio,omitempty"`
	Strategy            string             `json:"strategy"`
	ExitMode            string             `json:"exit_mode"`
	ExitSignal          string             `json:"exit_signal,omitempty"`
	Resolution          int                `json:"resolution"`
	AsOf                int64              `json:"as_of"`
	FeePercent          float64            `json:"fee_percent"`
	SlippagePercent     float64            `json:"slippage_percent"`
	RewardRisk          float64            `json:"reward_risk"`
	Stats               BacktestStats      `json:"stats"`
	Folds               []BacktestFold     `json:"folds"`
	Trades              []BacktestTrade    `json:"trades"`
	Limitations         []string           `json:"limitations"`
	Complete            bool               `json:"complete"`
	UnresolvedPositions int                `json:"unresolved_positions"`
}

func NewBacktestSignalsTool() mcp.Tool {
	return mcp.NewTool("backtest_signals",
		mcp.WithDescription("Evaluate fixed entry rules chronologically with expanding history, fees and adverse slippage. Includes sample size, approximate win-rate intervals, net R, equal-notional profit factor and hypothetical full-notional closed-trade return/drawdown. Not a multi-symbol portfolio backtest or a probability forecast. No API credentials required."),
		mcp.WithArray("candles", mcp.Items("object"), mcp.Required(), mcp.Description("221-10000 completed OHLCV candles with increasing regular-grid Unix timestamps; supply open and volume on every row.")),
		mcp.WithString("profile", mcp.Description("Optional BTC-only portfolio replay. low_risk: 4H entries, daily filters, 1% risk, 60% cash, scaled_trailing exits. high_risk: 1H entries, 4H UPTREND/SIDEWAYS above EMA50, RSI45-75, daily ATR/volume gates, 3% risk, no cash floor, 2 daily losses halt entries. High-risk defaults to trend_hold: require bullish exit-indicator state before entry, hold full position with initial emergency stop until bearish confirmation; scaled_trailing is optional legacy management. Requires daily_candles, initial_equity_thb, btc_thb, folds=1; high_risk also needs trend_candles. No live entries.")),
		mcp.WithString("symbol", mcp.Description("Required for risk profiles: btc_thb.")),
		mcp.WithNumber("initial_equity_thb", mcp.Description("Required positive starting THB equity for risk-profile portfolio simulation.")),
		mcp.WithArray("daily_candles", mcp.Items("object"), mcp.Description("Required for risk profiles: 220-10000 completed regular daily OHLCV candles, sufficient warmup before evaluation. Only daily candles closed before each entry are used.")),
		mcp.WithArray("trend_candles", mcp.Items("object"), mcp.Description("Required for high_risk BTC replay: 220-10000 completed 4H OHLCV bars; only bars closed before entry are used. high_risk requires 1H entry candles, daily_candles, initial_equity_thb and folds=1.")),
		mcp.WithString("strategy", mcp.Description("high_risk defaults to trend_confirmation: a fresh completed 4H close crossing above EMA50, confirmed by a green/higher-close 1H candle above that EMA within the next 4H window. One entry per reclaim event, with all risk gates. Other profiles default to breakout. Explicit alternatives: breakout, pullback, macd_cross, supertrend_flip, bollinger_breakout, ema_crossover. Trades expose entry_signal and entry_signal_at. Historical experiments, not live approvals.")),
		mcp.WithString("exit_mode", mcp.Description("fixed_target (unprofiled default), atr_trailing, bearish_signal, scaled_trailing (low-risk default), or trend_hold (high-risk default only). trend_hold retains initial stop/full position without break-even/partial/3R exits, then sells next actual open after bearish exit_signal. scaled_trailing preserves staged management. Initial stops always active.")),
		mcp.WithString("exit_signal", mcp.Description("For bearish_signal or trend_hold: macd_cross, supertrend_flip, bollinger_breakout or ema_crossover. trend_hold defaults to macd_cross and requires its bullish state before entry; bearish_signal defaults to entry strategy.")),
		mcp.WithNumber("resolution", mcp.Required(), mcp.Description("Candle timeframe in minutes.")),
		mcp.WithNumber("as_of", mcp.Required(), mcp.Description("Unix cutoff in seconds; every supplied candle must be closed by this time.")),
		mcp.WithNumber("folds", mcp.Description("Chronological evaluation blocks after 220 warmup candles, 1-10 (default up to 3, limited by available candles). Fixed parameters; no fitting or optimization.")),
		mcp.WithNumber("fee_percent", mcp.Description("Fee per side in percentage points, default 0.25; applies to both entries and exits.")),
		mcp.WithNumber("slippage_percent", mcp.Description("Adverse slippage per side in percentage points, default 0.1; spread is included in this assumption.")),
		mcp.WithNumber("reward_risk", mcp.Description("Gross target distance divided by stop distance, default 2.")))
}

func BacktestSignalsHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := utils.ValidateArgs(request.Params.Arguments)
	if err != nil {
		return utils.ErrorResult(err.Error())
	}
	raw, ok := args["candles"].([]any)
	if !ok || len(raw) < 221 || len(raw) > 10000 {
		return utils.ErrorResult("supply 221-10000 candles")
	}
	if err := requireCandleFields(raw, "open", "volume", "timestamp"); err != nil {
		return utils.ErrorResult(err.Error())
	}
	candles, err := parseOHLCV(raw)
	if err != nil {
		return utils.ErrorResult(err.Error())
	}
	resolution := utils.GetFloat64Arg(args, "resolution")
	cutoff := utils.GetFloat64Arg(args, "as_of")
	folds := utils.GetFloat64Arg(args, "folds", float64(min(3, len(candles)-220)))
	fee := utils.GetFloat64Arg(args, "fee_percent", .25)
	slippage := utils.GetFloat64Arg(args, "slippage_percent", .1)
	reward := utils.GetFloat64Arg(args, "reward_risk", 2)
	for _, v := range []float64{resolution, cutoff, folds, fee, slippage, reward} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return utils.ErrorResult("backtest inputs must be finite")
		}
	}
	if validResolutions[int(resolution)] == "" || resolution != math.Trunc(resolution) || cutoff <= 0 || cutoff != math.Trunc(cutoff) || cutoff > float64(time.Now().Unix()) || folds != math.Trunc(folds) || folds < 1 || folds > 10 || int(folds) > len(candles)-220 || fee < 0 || fee >= 100 || slippage < 0 || slippage >= 100 || reward <= 0 {
		return utils.ErrorResult("invalid timeframe, cutoff, folds, fees, slippage or reward/risk")
	}
	interval := int64(resolution) * 60
	for i, bar := range candles {
		if bar.Timestamp > int64(cutoff)-interval || (i > 0 && bar.Timestamp-candles[i-1].Timestamp != interval) {
			return utils.ErrorResult("candles must match resolution and all be completed by as_of")
		}
	}
	defaultStrategy := "breakout"
	if args["profile"] == "high_risk" {
		defaultStrategy = "trend_confirmation"
	}
	strategy := utils.GetStringArg(args, "strategy", defaultStrategy)
	if !validBacktestStrategy(strategy) {
		return utils.ErrorResult("unknown strategy")
	}
	if strategy == "trend_confirmation" && args["profile"] != "high_risk" {
		return utils.ErrorResult("trend_confirmation requires profile=high_risk")
	}
	exitMode := utils.GetStringArg(args, "exit_mode", "fixed_target")
	var profile *lowRiskBacktest
	if profileName, exists := args["profile"]; exists {
		high := profileName == "high_risk"
		expectedResolution := 240.0
		if high {
			expectedResolution = 60
		}
		if (profileName != "low_risk" && !high) || utils.GetStringArg(args, "symbol") != "btc_thb" || resolution != expectedResolution || (!high && strategy != "breakout" && strategy != "pullback") {
			return utils.ErrorResult("profile requires btc_thb; low_risk uses 240-minute breakout/pullback entries, high_risk uses 60-minute entries")
		}
		if _, exists := args["folds"]; !exists {
			folds = 1
		}
		if folds != 1 {
			return utils.ErrorResult("risk profiles require folds=1 to avoid artificial portfolio resets")
		}
		if _, exists := args["exit_mode"]; !exists {
			exitMode = "scaled_trailing"
			if high {
				exitMode = "trend_hold"
			}
		}
		if exitMode != "scaled_trailing" && (!high || exitMode != "trend_hold") {
			return utils.ErrorResult("low_risk requires scaled_trailing; high_risk supports trend_hold or scaled_trailing")
		}
		equity := utils.GetFloat64Arg(args, "initial_equity_thb")
		if equity <= 0 || math.IsNaN(equity) || math.IsInf(equity, 0) {
			return utils.ErrorResult("initial_equity_thb must be positive and finite")
		}
		rawDaily, ok := args["daily_candles"].([]any)
		if !ok || len(rawDaily) < 220 || len(rawDaily) > 10000 {
			return utils.ErrorResult("risk profiles require 220-10000 daily_candles")
		}
		if err := requireCandleFields(rawDaily, "open", "volume", "timestamp"); err != nil {
			return utils.ErrorResult(err.Error())
		}
		daily, err := parseOHLCV(rawDaily)
		if err != nil {
			return utils.ErrorResult(err.Error())
		}
		if err := validateChartWindow(daily, 1440, cutoff, time.Now().Unix()); err != nil {
			return utils.ErrorResult(err.Error())
		}
		profile = &lowRiskBacktest{daily: daily, equity: equity, initialEquity: equity, peak: equity, high: high}
		if high {
			rawTrend, ok := args["trend_candles"].([]any)
			if !ok || len(rawTrend) < 220 || len(rawTrend) > 10000 {
				return utils.ErrorResult("high_risk requires 220-10000 trend_candles")
			}
			if err := requireCandleFields(rawTrend, "open", "volume", "timestamp"); err != nil {
				return utils.ErrorResult(err.Error())
			}
			trend, err := parseOHLCV(rawTrend)
			if err != nil {
				return utils.ErrorResult(err.Error())
			}
			if err := validateChartWindow(trend, 240, cutoff, time.Now().Unix()); err != nil {
				return utils.ErrorResult(err.Error())
			}
			profile.trend = trend
		}
	}
	if exitMode != "fixed_target" && exitMode != "atr_trailing" && exitMode != "bearish_signal" && exitMode != "scaled_trailing" && exitMode != "trend_hold" {
		return utils.ErrorResult("unknown exit_mode")
	}
	if exitMode == "trend_hold" && (profile == nil || !profile.high) {
		return utils.ErrorResult("trend_hold requires profile=high_risk")
	}
	exitSignal := ""
	if exitMode == "bearish_signal" || exitMode == "trend_hold" {
		defaultSignal := strategy
		if exitMode == "trend_hold" {
			defaultSignal = "macd_cross"
		}
		exitSignal = utils.GetStringArg(args, "exit_signal", defaultSignal)
		if !validBacktestStrategy(exitSignal) || exitSignal == "breakout" || exitSignal == "pullback" || exitSignal == "trend_confirmation" {
			return utils.ErrorResult("exit_signal must be macd_cross, supertrend_flip, bollinger_breakout or ema_crossover")
		}
	}
	out, err := backtestSignals(ctx, candles, strategy, exitMode, exitSignal, int(folds), fee, slippage, reward, interval, profile)
	if err != nil {
		return utils.ErrorResult(err.Error())
	}
	out.Resolution, out.AsOf = int(resolution), int64(cutoff)
	out.FeePercent, out.SlippagePercent, out.RewardRisk = fee, slippage, reward
	return utils.ArtifactsResult(fmt.Sprintf("Historical %s signal evaluation: %d trades across %d chronological folds. Fixed rules; not a forecast or live execution model.", strategy, out.Stats.Trades, len(out.Folds)), out)
}

func backtestSignals(ctx context.Context, candles []Candle, strategy, exitMode, exitSignal string, folds int, fee, slippage, reward float64, interval int64, profile *lowRiskBacktest) (BacktestOutput, error) {
	out := BacktestOutput{Strategy: strategy, ExitMode: exitMode, ExitSignal: exitSignal, Complete: true, Trades: []BacktestTrade{}, Folds: []BacktestFold{}, Limitations: []string{
		"Entry-signal evaluation only: excludes multi-symbol ranking, daily volatility filters, portfolio sizing, exchange rounding and order-book liquidity.",
		"Assumes next-open market entry; live suggested entries may be unfilled. Stops gap to the open; stop wins when both stop and target are touched in one candle.",
		"Each fold closes remaining positions only if its final candle has trades. Otherwise unresolved positions are reported; no retrospective early exit is assumed.",
		"Parameters are fixed, not selected out of sample. Chronological folds are not proof of optimality or fitted walk-forward validation. Win-rate intervals use an approximate independent Bernoulli model and do not adjust for selection bias or serial dependence.",
		"Profit factor weights trades equally by notional. Compounded return/drawdown hypothetically reinvest full notional and observe closed trades only; they exclude intratrade drawdown and do not model live risk sizing. Do not compare average trade return with a whole-period buy-and-hold return.",
		"Chart crossover strategies use 1.5x ATR14 stops and the same target/fill/cost model; breakout and pullback retain their own stops. They are experimental candidates, not proven live filters.",
		"ATR trailing uses completed close minus 2x ATR14, never lowers the initial stop, and applies updates only on the next candle. It disables the fixed target; final_stop is the last active stop, while stop and net R retain initial risk.",
		"Bearish-signal exits use the opposite chart crossover/flip on a completed traded candle, filled at the next traded open with costs. Initial stops remain active; a gap below the stop takes priority. Fold-end exits are not bearish signals.",
		"Base scaled trailing confirms net +1R/+2R on closes; stop updates apply next bar and the half sale fills next traded open. High-risk instead uses a precomputed net 2R intrabar half-target, with active-stop precedence if both touched. Gaps can exceed risk budgets. Exit modes without a profile do not enforce portfolio filters or sizing.",
	}}
	if profile != nil {
		out.Profile = "low_risk"
		if profile.high {
			out.Profile = "high_risk"
		}
		out.Limitations[0] = "Low-risk profile enforces daily trend/EMA/ATR, 4H RSI/volume, BTC-only signals, planned net-stop risk and entry cash reserve. Portfolio metrics use actual allocations; stats retain equal/full-notional trade comparisons."
		out.Limitations = append(out.Limitations, "Low-risk portfolio is single-position BTC spot, THB-only starting cash; sizes include fees/slippage, cash floor applies at entry. Closed-equity metrics exclude any unresolved position and its partial proceeds. No exchange quantity rounding, live stop worker, latency or liquidity fills are simulated; gaps may exceed the 1% planned risk.")
		if profile.high {
			out.Limitations[0] = "High-risk BTC-only single-position replay: 4H UPTREND/SIDEWAYS and EMA50, 1H RSI45-75, daily ATR2-6%, volume validation, 3% planned net-stop risk, no cash floor, two daily losses stop entries. No multi-asset ranking or concurrent portfolio simulation."
			out.Limitations[len(out.Limitations)-1] = "High-risk sizes include fees/slippage; closed-equity excludes unresolved positions/partial proceeds. Volume THB uses hourly volume times close as an approximation. No order rounding/live stop worker/order-book fills; gaps can exceed 3% planned risk. This historical selection is in-sample evidence, not proof of general profitability."
			if exitMode == "trend_hold" {
				out.Limitations = append(out.Limitations, "Trend hold requires bullish exit-indicator state before entry and keeps the full position/initial emergency stop until a closed traded candle confirms bearish exit. No break-even, partial target, trailing stop or 3R exit applies; greater unrealized-profit giveback remains possible. Signal fills use next actual open; fold-end liquidation is separately labeled.")
			}
			if strategy == "trend_confirmation" {
				out.Limitations = append(out.Limitations, "Trend confirmation requires a newly closed 4H price/EMA50 reclaim plus closed 1H bullish recovery. It expires at the next 4H close and is consumed only by a filled entry, preventing repeated entries on the same event after a stop. entry_signal_at is the 4H confirmation time; entry_at is the later execution time. This rule was developed on the requested September sample, not validated out of sample.")
			}
		}
	}
	for fold := 0; fold < folds; fold++ {
		start := 220 + (len(candles)-220)*fold/folds
		end := 220 + (len(candles)-220)*(fold+1)/folds
		tradeStart := len(out.Trades)
		var position *BacktestTrade
		pendingExit := false
		pendingHalf := false
		pendingProfit := false
		consumedReclaim := int64(0)
		stop, target := 0.0, 0.0
		for i := start; i < end; i++ {
			if err := ctx.Err(); err != nil {
				return out, err
			}
			bar := candles[i]
			if bar.Synthetic || bar.Volume <= 0 {
				continue
			}
			if position == nil && i < end-1 {
				history := candles[:i]
				signal, suggestedStop := "NO_SIGNAL", 0.0
				signalAt := history[len(history)-1].Timestamp + interval
				switch strategy {
				case "breakout":
					result := detectBreakoutSignal(history, 20, 1.5, 1.5)
					signal, suggestedStop = result.Signal, result.SuggestedStop
				case "pullback":
					result := detectPullbackSignal(history, 20, 14, 40, 50)
					signal, suggestedStop = result.Signal, result.SuggestedStop
				case "trend_confirmation":
					signalAt = profile.trendReclaim(history, bar.Timestamp)
					if signalAt > 0 && signalAt != consumedReclaim {
						signal = "4h_ema50_reclaim"
					}
				default:
					if chartEntrySignal(history, strategy) {
						signal = "CHART_BUY"
					}
					suggestedStop = history[len(history)-1].Close - 1.5*atrFromCandles(history, 14)
				}
				entry := bar.Open * (1 + slippage/100)
				if profile != nil && signal != "NO_SIGNAL" {
					if !profile.permits(history, bar.Timestamp) {
						continue
					}
					if exitMode == "trend_hold" && !chartSupportsLong(history, exitSignal) {
						profile.reject("entry_exit_trend")
						continue
					}
					suggestedStop = history[len(history)-21].Low
					for _, prior := range history[len(history)-20 : len(history)-1] {
						suggestedStop = math.Min(suggestedStop, prior.Low)
					}
					if profile.high {
						suggestedStop = math.Max(suggestedStop, entry-1.5*atrFromCandles(history, 14))
					}
				}
				if signal != "NO_SIGNAL" && suggestedStop > 0 && suggestedStop < bar.Open {
					entrySignal := strategy
					if strategy == "trend_confirmation" {
						entrySignal = signal
					}
					position = &BacktestTrade{EntryAt: bar.Timestamp, Entry: entry, EntrySignal: entrySignal, EntrySignalAt: signalAt}
					if strategy == "trend_confirmation" {
						consumedReclaim = signalAt
					}
					stop, target = suggestedStop, entry+reward*(entry-suggestedStop)
					if exitMode != "fixed_target" {
						target = 0
					}
					position.Stop, position.Target = stop, target
					if profile != nil {
						allocation, err := profile.allocation(entry, stop, fee, slippage)
						if err != nil {
							return out, err
						}
						position.AllocationPercent = 100 * allocation
					}
				}
			}
			if position == nil {
				continue
			}
			if pendingHalf && bar.Open > stop {
				position.PartialExit = &BacktestPartialExit{At: bar.Timestamp, Price: bar.Open * (1 - slippage/100), Fraction: .5}
				pendingHalf = false
			}
			exit, reason := backtestExit(bar, stop, target)
			if pendingProfit && bar.Open > stop {
				exit, reason = bar.Open, "net_3r"
			}
			if pendingExit && bar.Open > stop {
				exit, reason = bar.Open, "bearish_signal"
			}
			if profile != nil && profile.high && exitMode == "scaled_trailing" && reason == "" && position.PartialExit == nil {
				cost := position.Entry * (1 + fee/100)
				netRisk := 1 - position.Stop*(1-slippage/100)*(1-fee/100)/cost
				takeHalf := cost * (1 + 2*netRisk) / ((1 - slippage/100) * (1 - fee/100))
				if bar.High >= takeHalf {
					position.PartialExit = &BacktestPartialExit{At: bar.Timestamp + interval, Price: takeHalf * (1 - slippage/100), Fraction: .5}
				}
			}
			if reason == "" && i == end-1 {
				exit, reason = bar.Close, "end_of_fold"
			}
			if reason != "" {
				position.FinalStop = stop
				exit *= 1 - slippage/100
				position.Exit, position.ExitAt, position.Reason = exit, bar.Timestamp+interval, reason
				if reason == "bearish_signal" || reason == "net_3r" {
					position.ExitAt = bar.Timestamp
				}
				position.NetReturnPercent = (exit*(1-fee/100)/(position.Entry*(1+fee/100)) - 1) * 100
				if partial := position.PartialExit; partial != nil {
					partialReturn := (partial.Price*(1-fee/100)/(position.Entry*(1+fee/100)) - 1) * 100
					position.NetReturnPercent = partial.Fraction*partialReturn + (1-partial.Fraction)*position.NetReturnPercent
				}
				if math.Abs(position.NetReturnPercent) < 1e-12 {
					position.NetReturnPercent = 0
				}
				stopReturn := (position.Stop*(1-slippage/100)*(1-fee/100)/(position.Entry*(1+fee/100)) - 1) * 100
				position.NetR = position.NetReturnPercent / -stopReturn
				if profile != nil {
					profile.close(*position)
				}
				out.Trades = append(out.Trades, *position)
				position = nil
				pendingExit = false
				pendingHalf = false
				pendingProfit = false
			} else if exitMode == "atr_trailing" {
				trailing := computeTrailingStop(bar.Close, atrFromCandles(candles[:i+1], 14), 2, position.Entry)
				stop = math.Max(stop, trailing.TrailingStop)
			} else if exitMode == "bearish_signal" || exitMode == "trend_hold" {
				pendingExit = chartExitSignal(candles[:i+1], exitSignal)
			} else if exitMode == "scaled_trailing" {
				cost := position.Entry * (1 + fee/100)
				netRisk := 1 - position.Stop*(1-slippage/100)*(1-fee/100)/cost
				closeReturn := bar.Close*(1-slippage/100)*(1-fee/100)/cost - 1
				if closeReturn >= netRisk {
					breakEven := cost / ((1 - slippage/100) * (1 - fee/100))
					stop = math.Max(stop, breakEven)
				}
				if position.PartialExit == nil && closeReturn >= 2*netRisk && (profile == nil || !profile.high) {
					pendingHalf = true
				}
				if position.PartialExit != nil {
					multiplier := 2.0
					if profile != nil && profile.high {
						multiplier = 1.5
					}
					trailing := computeTrailingStop(bar.Close, atrFromCandles(candles[:i+1], 14), multiplier, position.Entry)
					stop = math.Max(stop, trailing.TrailingStop)
				}
				if profile != nil && profile.high && closeReturn >= 3*netRisk {
					pendingProfit = true
				}
			}
		}
		unresolved := 0
		if position != nil {
			unresolved = 1
			out.UnresolvedPositions++
			out.Complete = false
		}
		out.Folds = append(out.Folds, BacktestFold{StartAt: candles[start].Timestamp, EndAt: candles[end-1].Timestamp + interval, Stats: summarizeBacktest(out.Trades[tradeStart:]), UnresolvedPositions: unresolved})
	}
	out.Stats = summarizeBacktest(out.Trades)
	if profile != nil {
		out.Portfolio = profile.result()
	}
	if out.Stats.Trades < 30 {
		out.Limitations = append(out.Limitations, "Fewer than 30 closed trades: a small descriptive sample, not reliable evidence of predictive superiority.")
	}
	return out, nil
}

func backtestExit(bar Candle, stop, target float64) (float64, string) {
	if bar.Open <= stop {
		return bar.Open, "stop_gap"
	}
	if target > 0 && bar.Open >= target {
		return target, "target_gap"
	}
	if bar.Low <= stop {
		return stop, "stop"
	}
	if target > 0 && bar.High >= target {
		return target, "target"
	}
	return 0, ""
}

func summarizeBacktest(trades []BacktestTrade) BacktestStats {
	out := BacktestStats{Trades: len(trades)}
	if len(trades) == 0 {
		return out
	}
	total, sumR, gains, losses := 0.0, 0.0, 0.0, 0.0
	equity, peak, drawdown := 1.0, 1.0, 0.0
	for _, trade := range trades {
		total += trade.NetReturnPercent
		sumR += trade.NetR
		equity *= 1 + trade.NetReturnPercent/100
		peak = math.Max(peak, equity)
		drawdown = math.Max(drawdown, (peak-equity)/peak*100)
		if trade.NetReturnPercent > 0 {
			out.Wins++
			gains += trade.NetReturnPercent
		} else {
			losses -= trade.NetReturnPercent
		}
	}
	winRate, average := 100*float64(out.Wins)/float64(len(trades)), total/float64(len(trades))
	out.WinRatePercent, out.AverageNetReturnPercent = &winRate, &average
	averageR, compounded := sumR/float64(len(trades)), (equity-1)*100
	out.AverageNetR, out.ClosedTradeCompoundedReturnPercent, out.MaxClosedTradeDrawdownPercent = &averageR, &compounded, &drawdown
	if losses > 0 {
		factor := gains / losses
		out.ProfitFactor = &factor
	}
	n, p, z := float64(len(trades)), float64(out.Wins)/float64(len(trades)), 1.959963984540054
	denominator := 1 + z*z/n
	center := (p + z*z/(2*n)) / denominator
	half := z * math.Sqrt(p*(1-p)/n+z*z/(4*n*n)) / denominator
	lower, upper := math.Max(0, center-half)*100, math.Min(1, center+half)*100
	out.WinRateLower95, out.WinRateUpper95 = &lower, &upper
	return out
}

func validBacktestStrategy(strategy string) bool {
	switch strategy {
	case "breakout", "pullback", "macd_cross", "supertrend_flip", "bollinger_breakout", "ema_crossover", "trend_confirmation":
		return true
	default:
		return false
	}
}

func chartEntrySignal(candles []Candle, strategy string) bool {
	last := candles[len(candles)-1]
	if last.Synthetic || last.Volume <= 0 {
		return false
	}
	prices := make([]float64, len(candles))
	for i, bar := range candles {
		prices[i] = bar.Close
	}
	switch strategy {
	case "macd_cross":
		return macdReading(prices).BullishCross
	case "supertrend_flip":
		return supertrendReading(candles).BullishFlip
	case "bollinger_breakout":
		return bollingerReading(prices).UpperCross
	case "ema_crossover":
		fast, slow := calculateEMA(prices, 20), calculateEMA(prices, 50)
		n := len(prices) - 1
		return fast[n] > slow[n] && fast[n-1] <= slow[n-1]
	default:
		return false
	}
}

func chartExitSignal(candles []Candle, strategy string) bool {
	last := candles[len(candles)-1]
	if last.Synthetic || last.Volume <= 0 {
		return false
	}
	prices := make([]float64, len(candles))
	for i, bar := range candles {
		prices[i] = bar.Close
	}
	switch strategy {
	case "macd_cross":
		return macdReading(prices).BearishCross
	case "supertrend_flip":
		return supertrendReading(candles).BearishFlip
	case "bollinger_breakout":
		return bollingerReading(prices).LowerCross
	case "ema_crossover":
		fast, slow := calculateEMA(prices, 20), calculateEMA(prices, 50)
		n := len(prices) - 1
		return fast[n] < slow[n] && fast[n-1] >= slow[n-1]
	default:
		return false
	}
}
