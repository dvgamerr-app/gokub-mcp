---
name: playbook
description: >-
  Playbook for swing-trading the long side on Bitkub (THB pairs) using the gokub-mcp tools. Use when asked to find a trade, screen coins, evaluate an entry, size a position, place/manage an order, or review trading performance on Bitkub. Encodes the risk rules, the screen→regime→signal→size→validate→place→manage→log flow, and Bitkub-specific constraints (no native stop/OCO).
license: MIT
author: Kananek T.
version: 0.9.2
category: trading
---

# Bitkub Trade Playbook

Long-only swing trading on Bitkub THB pairs via the gokub-mcp tools. The tools are
the hands; this is the brain. Follow the flow, respect the guardrails, never skip the
validation gate.

## Native MCP workflow

Use `analyze_market_trades(trend_resolution=240, entry_resolution=15,
target_net_percent=2, risk_percent=2)` for a full scan. It analyzes every liquid
exchange-only THB pair, rejects broker/frozen pairs, checks completed fresh candles at one cutoff,
relative strength against BTC, EMA, daily ATR, signals, open orders and journal positions, then returns
fee-aware plans and validation results. User-specified timeframes override these
defaults. Do not write JS, shell scripts, or custom API calls to duplicate this flow.

Use the existing MCP tools directly for focused follow-ups:
- `get_market_screener(exchange_only=true, limit=0)` returns ALL passing pairs.
- `get_historical_candles(..., closed_only=true)` excludes forming candles, keeps
  the last update for duplicate timestamps, and fills no-trade gaps with the previous
  close and zero volume. These bars are marked `synthetic`; inspect `history_metadata`
  for the last actual candle. Never treat a synthetic bar as a new trade or enter on
  a zero-volume latest entry bar. Missing/out-of-window source history still errors.
  Pass numeric prices directly.
- Read `complete`, `analysis_error_count`, `screen_stats`, and each result's `error`;
  report unavailable data separately from a failed trading condition.
- For a scan every 4 hours with 1-hour entries, use `trend_resolution=240`
  and `entry_resolution=60`. Read the latest completed candle's `breakout` and
  `pullback` and every item in `recent_entry_signals`. The history covers the
  prior four hourly closes, including the previous scan boundary. Report each
  signal with its close time in the user's timezone, even when nothing can trade.
  An empty array means no earlier signal. If the array is missing or null,
  replay the relevant closed candles with the entry detectors at each hourly
  close, or report the gap if data is unavailable. Skip synthetic and zero-volume
  candles. Historical signals are for review only. All entries still require
  a signal on the latest completed candle and the existing trade validation.
- Use `analyze_chart(candles, resolution, as_of)` for closed-candle MACD12/26/9,
  Bollinger20/2, Supertrend10/3, anchored VWAP and existing EMA/RSI/ATR/DMI readings.
  Native analysis includes entry-timeframe readings as `chart`. They are diagnostics,
  not extra votes or automatic live-entry signals. Inspect notes, synthetic counts
  and VWAP availability; match history, anchors and initialization before claiming
  TradingView numerical parity. Never use CAPM as a short-term chart forecast.
- For historical signal evidence, use `backtest_signals` with completed timestamped
  candles, resolution and a fixed `as_of`. Inspect costs, fold results and trade count.
  Strategies include breakout, pullback, macd_cross, supertrend_flip,
  bollinger_breakout and ema_crossover. Inspect net returns/R, profit factor,
  approximate intervals and cost sensitivity rather than win rate alone. Folds
  are chronological fixed-rule evaluations, not parameter-fit OOS evidence.
  If `complete=false` or `unresolved_positions>0`, report the missing outcomes.
  This tests entry signals only, not the full multi-symbol workflow. Never interpret
  a regime score as a win probability or claim accuracy without measured evidence.
- `can_trade=true` is an analysis result, not an executed or guaranteed trade.
  Inspect the plan and current state before placing an authorized order using the
  existing order tools. Keep the client-side stop requirement.

The manual flow below documents the same individual steps. Prefer the native
workflow for scans; it never submits orders or starts a background stop worker.

## Execution discipline (never violate)

- **Run the full flow autonomously.** Never pause mid-flow to ask whether to continue. Screen → regime → signal → size → validate → decide — all in one pass.
- **Report results, not options.** End with a decision table (pass/fail per coin, with entry/stop/TP for any that pass) and the reason. Never end with "ถ้าต้องการจะรันต่อ…" or any conditional offer.
- **No raw data dumps.** Never return raw candle arrays or large result blobs to the user. Summarize each intermediate step in ≤ 1 line.

## Hard guardrails (never violate)

- **Risk ≤ 2% of equity per trade.** Size from the stop, not from a fixed amount.
- **Long only, uptrend only.** No shorting, no counter-trend entries.
- **No entry unless `validate_trade_setup` returns `can_trade=true`.** This is the gate.
- **Target 1–2% net profit on position value**, including both-leg fees and a spread allowance. Require net reward at least as large as net stop loss. No trade has a guaranteed profit.
- **Bitkub has NO native stop/OCO.** Protect positions with `client_side_stop_worker`
  (poll it on a loop until `triggered=true`). Never assume a resting stop exists.
- **Never lower a trailing stop.** Move it up only.
- **No averaging down** on a short-term plan.

## Key mechanic: indicators need candles

The analysis tools (`check_market_regime`, `calculate_atr`, `calculate_rsi`,
`detect_breakout_signal`, `detect_pullback_signal`, `calculate_ema`, `calculate_roc`)
take **arrays** (prices or OHLCV candles), not a symbol. So always:

1. `get_historical_candles(symbols=[symbol], format="close", closed_only=true)` returns `result.prices[]` for a single symbol; multi-symbol output uses `result.symbols[symbol]`.
2. Pass numeric price arrays directly into price-based tools (EMA, RSI, ROC), or use `result.candles` for OHLCV tools. Do not stringify prices or candle objects.

Use completed OHLCV candles for regime so Wilder ADX is available. Price-only
regime input has `adx_available=false`; do not treat zero as a measured ADX.
For OHLC input, regime requires ADX ≥25, matching +DI/-DI and net price direction.
A high count of rising candles cannot bypass a weak ADX. Use 600–1000 trend bars
when possible to reduce EMA200 initialization sensitivity; native scans request 1000.
Malformed candle rows and unavailable exit data now error; do not report them as
failed signals or safe holds. Historical candles default to `closed_only=true`.
Preserve numeric precision until exchange rounding.

Use 240 minutes (4H) for regime and relative strength, **daily (1440) candles for
the 2–6% ATR filter**, and 15 minutes
for entry signals and stops, unless the user specifies other timeframes.

## The flow

### Step 0 — Pre-session portfolio review (always run first)

Before screening for new trades, check what you already hold.

1. `get_trade_history(status_filter=open)` — list all open positions.
2. For each open position:
   - `get_historical_candles(symbols=[symbol], resolution=15, closed_only=true)` → `check_exit_signals(candles)`.
   - If result has `should_exit=true` or ≥ 2 exit reasons → **exit immediately**:
     `place_limit_order(side=sell)` → `log_trade_exit(trade_id, exit_price, exit_reason)`.
   - `check_trade_pnl(symbol, entry, qty, stop)` — note current R to inform next steps.
3. If available THB < **200 THB** (the highest `min_quote_size` across all symbols) after
   exits → do **not** open new positions this session. Review only. Do **not** ask the user
   — decide silently based on `get_wallet_balance` result.

Only after all urgent exits are handled, proceed to step 1 for new entries.

---

1. **Shortlist** — `get_market_screener(exchange_only=true, limit=0)` (volume, spread,
   depth). Scan eligible Exchange THB pairs and keep the 5–10 most liquid. If the user
   names a pair, restrict the shortlist to that pair if it passes the screen.
   In the manual flow, call `get_my_open_orders` once per shortlisted pair before
   evaluating a new entry. Skip entry if the pair has pending orders or its order
   status is unknown. For Bitkub error 61, skip the broker pair without retrying.
   For native scans, use the open-order checks in `analyze_market_trades`.
2. **Regime filter** — `get_historical_candles` (4H, closed only) → `check_market_regime(candles=...)`.
   Trade only if UPTREND. (Confirm with `calculate_ema`: close > EMA200, EMA50 > EMA200.)
3. **Relative strength** — `calculate_relative_strength_rank(symbols={sym: prices, ...},
   benchmark=btc_thb)`. `symbols` is an **object** of `symbol: prices[]` (4H close prices
   from `get_historical_candles(..., resolution=240, format="close", closed_only=true)` per symbol), not a plain array of
   symbol names. Use a common `as_of` cutoff and align the arrays. Benchmark data is
   required. Keep top-three names that also have `outperforms_benchmark=true`; BTC
   itself can pass as the benchmark. `top3` alone does not establish outperformance.
4. **Volatility fit** — fetch completed `resolution=1440` candles, then
   `calculate_atr(candles, period=14)` → keep daily ATR% in the 2–6% zone. Native
   analysis exposes this as `daily_atr`; `trend_atr` is not the daily gate input.
5. **Entry signal** (entry timeframe) — `detect_breakout_signal` (close above 20-bar high
   + volume ≥1.5×) or `detect_pullback_signal` (preceding decline toward EMA20 + bullish price recovery + rising RSI in 40–50; also
   reports `volume_ratio` — use it for step 7's `volume_ok`, pullback has no built-in
   volume gate the way breakout does).
6. **Size** — `get_wallet_balance` (use `available`, not `total_thb` — that includes funds
   reserved in open orders) → `calculate_position_size(balance, risk_percent=2, entry,
   stop, maker_fee, taker_fee)`. Stop from signal's `suggested_stop` (swing low or
   1.5×ATR). Fees from `get_fee_schedule` chain straight through: its `maker_fee`/
   `taker_fee` are already percentage points (e.g. `0.25` = 0.25%), same unit
   `calculate_position_size` expects.
7. **Gate** — `validate_trade_setup` with the metrics above (its input is
   `position_value_thb`, matching `calculate_position_size`'s output field of the same
   name — not `position_value`). Stop here if `can_trade=false`.
8. **Round** — `get_symbol_rules` → `round_to_exchange_rules(symbol, price, qty)`. Reject
   if `valid=false` (below min notional).
9. **Profit check** — `simulate_trade` with an explicit target for 1–2% net on position value, including both-leg fees and spread. Reject if net reward is smaller than net stop loss.
10. **Place + log** — `place_limit_order(side=buy)` then `log_trade_entry` → keep the
    `trade_id`.
11. **Protect** — arm `client_side_stop_worker(symbol, side=sell, trigger=stop,
    limit_price, qty)` and poll it (e.g. via `/loop`) until triggered.

## Managing an open trade

- **PnL check** — `check_trade_pnl(symbol, entry, qty, stop)` (fetches price; nets fees).
- **At +1R** — move stop to break-even (re-arm `client_side_stop_worker` at entry).
- **At the net target** — take profit; alternatively take partial and switch to `calculate_trailing_stop(candles,
  atr_multiplier=2)`; re-arm the worker at the new level.
- **Emergency exit** — `check_exit_signals(candles)`: STRUCTURE_BREAK or 2+ reasons →
  exit now (`place_limit_order(side=sell)` or let the worker fire).
- **On exit** — `log_trade_exit(trade_id, exit_price, exit_reason)` (computes net PnL + R).

## Review (weekly)

- `get_trade_history(status_filter=closed)` and `calculate_expectancy`. Expectancy =
  win% × avgWinR − (1−win%) × avgLossR. If negative, change ONE variable and re-test.

## Minimum order size per symbol (`min_quote_size`)

The minimum THB amount per buy order (`place_limit_order side=buy`). Source: `GET /api/v3/market/symbols`.

| Min (THB) | Symbols |
|-----------|---------|
| **200 THB** | NEXO |
| **10 THB** | ALL SYMBOL _(all `_THB` pairs)_ |

> Step 8 (`round_to_exchange_rules`) rejects orders below this threshold (`valid=false`). Never place an order smaller than the symbol's `min_quote_size`.

## Notes

- **All tool calls** (including `round_to_exchange_rules`, `get_historical_candles`, `check_trade_pnl`, etc.) must receive symbols in lowercase `coin_thb` format (e.g. `btc_thb`, `eth_thb`). **Never pass `THB_BTC` or uppercase** — the MCP library normalizes the format for the Bitkub API internally; your job is only to pass `coin_thb`.
- `place_limit_order` amount: **buy = THB to spend**, **sell = coin quantity**.
- Fees are charged both legs — the PnL/sizing tools already net them; don't double-count.
- The trade journal is a flat file (`trades.json`, override with env `TRADES_FILE`).
