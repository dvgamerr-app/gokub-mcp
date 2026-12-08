package tools

import (
	"fmt"
	"math"
)

type lowRiskBacktest struct {
	daily         []Candle
	trend         []Candle
	high          bool
	equity        float64
	initialEquity float64
	lossDay       int64
	losses        int
	peak          float64
	drawdown      float64
	rejections    map[string]int
}

type BacktestPortfolio struct {
	InitialEquity            float64        `json:"initial_equity_thb"`
	ClosedEquity             float64        `json:"closed_equity_thb"`
	ClosedReturnPercent      float64        `json:"closed_return_percent"`
	MaxClosedDrawdownPercent float64        `json:"max_closed_drawdown_percent"`
	RiskLimitPercent         float64        `json:"risk_limit_percent"`
	CashReservePercent       float64        `json:"cash_reserve_percent"`
	RejectedEntries          map[string]int `json:"rejected_entries"`
}

func (p *lowRiskBacktest) reject(reason string) bool {
	if p.rejections == nil {
		p.rejections = map[string]int{}
	}
	p.rejections[reason]++
	return false
}

func (p *lowRiskBacktest) permits(history []Candle, at int64) bool {
	day := (at + 7*3600) / 86400
	if p.lossDay != day {
		p.lossDay, p.losses = day, 0
	}
	limit := 3
	if p.high {
		limit = 2
	}
	if p.losses >= limit {
		return p.reject("daily_loss_limit")
	}
	end := 0
	for end < len(p.daily) && p.daily[end].Timestamp+86400 <= at {
		end++
	}
	if end < 220 {
		return p.reject("daily_warmup")
	}
	if at-(p.daily[end-1].Timestamp+86400) >= 86400 {
		return p.reject("stale_daily_history")
	}
	daily := p.daily[:end]
	latest := daily[end-1]
	if latest.Synthetic || latest.Volume <= 0 {
		return p.reject("daily_no_trades")
	}
	if p.high {
		return p.permitsHighRisk(history, daily, at)
	}
	prices := make([]float64, end)
	for i, bar := range daily {
		prices[i] = bar.Close
	}
	regime := analyzeMarketRegime(prices, 20, calculateDMI(daily, 14), true)
	ema200, ema50 := calculateEMA(prices, 200), calculateEMA(prices, 50)
	entryPrices := make([]float64, len(history))
	for i, bar := range history {
		entryPrices[i] = bar.Close
	}
	if latest.Close <= ema200[end-1] || ema50[end-1] <= ema200[end-1] {
		return p.reject("daily_ema_trend")
	}
	if calculateRSI(entryPrices, 14) <= 50 {
		return p.reject("entry_rsi")
	}
	atrPercent := 100 * atrFromCandles(daily, 14) / latest.Close
	volume := 0.0
	for _, bar := range history[len(history)-21 : len(history)-1] {
		volume += bar.Volume / 20
	}
	last := history[len(history)-1]
	gate := evaluateTradeSetup(ValidateSetupInput{
		Regime: regime.Regime, RSTop: true, ATRPercent: atrPercent, ATRMin: 2, ATRMax: 6,
		HasSignal: true, VolumeOK: volume > 0 && last.Volume >= 1.5*volume,
		PositionValue: .4 * p.equity, Balance: p.equity,
	})
	if !gate.CanTrade {
		for check, passed := range gate.Checklist {
			if !passed {
				p.reject(check)
			}
		}
	}
	return gate.CanTrade
}

func (p *lowRiskBacktest) allocation(entry, stop, fee, slippage float64) (float64, error) {
	risk := 1 - stop*(1-slippage/100)*(1-fee/100)/(entry*(1+fee/100))
	if risk <= 0 || math.IsNaN(risk) || math.IsInf(risk, 0) {
		return 0, fmt.Errorf("invalid net initial stop risk")
	}
	if p.high {
		return math.Min(1, .03/risk), nil
	}
	return math.Min(.4, .01/risk), nil
}

func (p *lowRiskBacktest) close(trade BacktestTrade) {
	p.equity *= 1 + trade.AllocationPercent/100*trade.NetReturnPercent/100
	p.peak = math.Max(p.peak, p.equity)
	p.drawdown = math.Max(p.drawdown, 100*(p.peak-p.equity)/p.peak)
	day := (trade.ExitAt + 7*3600) / 86400
	if p.lossDay != day {
		p.lossDay, p.losses = day, 0
	}
	if trade.NetReturnPercent < 0 {
		p.losses++
	}
}

func (p *lowRiskBacktest) result() *BacktestPortfolio {
	risk, cash := 1.0, 60.0
	if p.high {
		risk, cash = 3, 0
	}
	return &BacktestPortfolio{InitialEquity: p.initialEquity, ClosedEquity: p.equity,
		ClosedReturnPercent: 100 * (p.equity/p.initialEquity - 1), MaxClosedDrawdownPercent: p.drawdown,
		RiskLimitPercent: risk, CashReservePercent: cash, RejectedEntries: p.rejections}
}
