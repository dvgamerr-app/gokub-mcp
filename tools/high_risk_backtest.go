package tools

import "math"

func (p *lowRiskBacktest) trendReclaim(history []Candle, at int64) int64 {
	end := 0
	for end < len(p.trend) && p.trend[end].Timestamp+14400 <= at {
		end++
	}
	if end < 220 || len(history) < 2 {
		return 0
	}
	last, prior := p.trend[end-1], p.trend[end-2]
	closedAt := last.Timestamp + 14400
	if at-closedAt >= 14400 || last.Synthetic || prior.Synthetic || last.Volume <= 0 || prior.Volume <= 0 {
		return 0
	}
	prices := make([]float64, end)
	for i, bar := range p.trend[:end] {
		prices[i] = bar.Close
	}
	ema := calculateEMA(prices, 50)
	if last.Close <= ema[end-1] || prior.Close > ema[end-2] {
		return 0
	}
	current, previous := history[len(history)-1], history[len(history)-2]
	if current.Timestamp+3600 != at || current.Synthetic || previous.Synthetic || current.Volume <= 0 || previous.Volume <= 0 || current.Close <= current.Open || current.Close <= previous.Close || current.Close <= ema[end-1] {
		return 0
	}
	return closedAt
}

func chartSupportsLong(candles []Candle, signal string) bool {
	last := candles[len(candles)-1]
	if last.Synthetic || last.Volume <= 0 {
		return false
	}
	prices := make([]float64, len(candles))
	for i, bar := range candles {
		prices[i] = bar.Close
	}
	switch signal {
	case "macd_cross":
		return macdReading(prices).Histogram > 0
	case "supertrend_flip":
		return supertrendReading(candles).Direction == "UPTREND"
	case "bollinger_breakout":
		return last.Close > bollingerReading(prices).Basis
	case "ema_crossover":
		fast, slow := calculateEMA(prices, 20), calculateEMA(prices, 50)
		return fast[len(prices)-1] > slow[len(prices)-1]
	default:
		return false
	}
}

func (p *lowRiskBacktest) permitsHighRisk(history, daily []Candle, at int64) bool {
	end := 0
	for end < len(p.trend) && p.trend[end].Timestamp+14400 <= at {
		end++
	}
	if end < 220 {
		return p.reject("trend_warmup")
	}
	trend := p.trend[:end]
	last := trend[end-1]
	if at-last.Timestamp-14400 >= 14400 || last.Synthetic || last.Volume <= 0 {
		return p.reject("trend_unavailable")
	}
	prices := make([]float64, end)
	for i, bar := range trend {
		prices[i] = bar.Close
	}
	ema := calculateEMA(prices, 50)
	if last.Close <= ema[end-1] {
		return p.reject("trend_ema50")
	}
	entryPrices := make([]float64, len(history))
	for i, bar := range history {
		entryPrices[i] = bar.Close
	}
	rsi := calculateRSI(entryPrices, 14)
	if rsi < 45 || rsi > 75 {
		return p.reject("entry_rsi")
	}
	n := len(history)
	volumeTHB, volumeMean := 0.0, 0.0
	for _, bar := range history[n-24:] {
		volumeTHB += bar.Volume * bar.Close
	}
	for _, bar := range history[n-21 : n-1] {
		volumeMean += bar.Volume / 20
	}
	if volumeTHB < 5000000 || math.Abs(history[n-1].Close/history[n-25].Close-1) > .2 {
		return p.reject("market_liquidity_or_chase")
	}
	regime := analyzeMarketRegime(prices, 20, calculateDMI(trend, 14), true)
	gate := evaluateTradeSetup(ValidateSetupInput{RiskProfile: "high_risk", Regime: regime.Regime, RSTop: true,
		ATRPercent: 100 * atrFromCandles(daily, 14) / daily[len(daily)-1].Close, ATRMin: 2, ATRMax: 6,
		HasSignal: true, VolumeOK: volumeMean > 0 && history[n-1].Volume >= 1.5*volumeMean,
		PositionValue: p.equity, Balance: p.equity})
	if !gate.CanTrade {
		for name, passed := range gate.Checklist {
			if !passed {
				p.reject(name)
			}
		}
	}
	return gate.CanTrade
}
