<div align="center">

# 🚀 Bitkub MCP Server

[![CodeQL](https://github.com/dvgamerr-app/gokub-mcp/actions/workflows/codeql-analysis.yml/badge.svg)](https://github.com/dvgamerr-app/gokub-mcp/actions/workflows/codeql-analysis.yml)
[![Go Version](https://img.shields.io/badge/Go-1.25.5+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Discord](https://img.shields.io/badge/Discord-Join%20Us-7289DA?style=flat&logo=discord)](https://discord.gg/QDccF497Mw)

**Model Context Protocol server for Bitkub Cryptocurrency Exchange API**

_เชื่อมต่อ Claude Desktop กับ Bitkub Exchange ผ่าน MCP Protocol_

![logo](./docs/logo-ai.png)

[Features](#-features) • [Installation](#-installation) • [API Tools](#-available-tools) • [Configuration](#-configuration) • [Community](#-community)

</div>

---

## ✨ Features

<table>
<tr>
<td width="50%">

### 🎯 Core Features

- ✅ **MCP 2026-07-28** - Built with the official Go SDK
- 🌐 **Streamable HTTP** - Stateless `/mcp` endpoint
- 🔐 **Secure** - HMAC SHA256 signature
- 💰 **Wallet** - View balances & transactions

</td>
<td width="50%">

### 🚀 Developer Experience

- 💎 **Go-Bitkub SDK** - Full API v3 support
- 🧠 **Integration** - with Claude Desktop
- 📊 **Market Data** - Real-time ticker & depth
- 📖 **Order** - Track open orders

</td>
</tr>
</table>

## 🔧 Installation

> Fastest path: **install the server → register it as an MCP server in Claude Code / Codex →
> install the `bitkub-trade` playbook plugin.** Steps 3–5 are the important part.

### 1️⃣ Install the MCP server

Requires Go 1.25.5 or newer.

```bash
go install github.com/dvgamerr-app/gokub-mcp@latest
```

This installs `gokub-mcp` to `$(go env GOPATH)/bin` by default.

Windows default path:

```powershell
# PowerShell
Write-Output "$env:USERPROFILE\go\bin\gokub-mcp.exe"
```

```cmd
:: cmd.exe
echo %USERPROFILE%\go\bin\gokub-mcp.exe
```

```nu
# NuShell
$env.USERPROFILE | path join go bin gokub-mcp.exe
```

```bash
# macOS/Linux default
$(go env GOPATH)/bin/gokub-mcp
```

For local development from a clone:

```bash
git clone https://github.com/dvgamerr-app/gokub-mcp.git
cd gokub-mcp
go install .
```

> Prefer containers? Use [🐳 Docker](#-docker) (Streamable HTTP mode).

### 2️⃣ Credentials

The server reads `BTK_APIKEY` / `BTK_SECRET` from its **environment** — pass them when you
register the server (steps 3–4), so no `.env` file is required. For a plain local
`go run .`, a `.env` in the repo root still works:

```bash
BTK_APIKEY=your_api_key
BTK_SECRET=your_secret_key
```

In OpenBot, saving keys in the Vault does not pass them to a Marketplace app automatically.
Configure both variables in the `gokub-mcp` app's stdio environment in Marketplace.
A successful server connection or tool list only checks MCP startup. To verify the keys
reached the server, call the read-only `get_wallet_balance` tool. The
`analyze_market_trades` tool also needs credentials to check the wallet, fees, and open orders.
Public market-data tools such as `get_symbols` are available without keys.

### 3️⃣ Register the MCP server in Claude Code

The current way is the `claude mcp add` CLI (replaces hand-editing JSON). Pass the env
inline with `-e`:

```bash
claude mcp add bitkub \
  -e BTK_APIKEY=your_api_key \
  -e BTK_SECRET=your_secret_key \
  -- "$(go env GOPATH)/bin/gokub-mcp"
```

Windows:

```powershell
# PowerShell
claude mcp add bitkub `
  -e BTK_APIKEY=your_api_key `
  -e BTK_SECRET=your_secret_key `
  -- "$env:USERPROFILE\go\bin\gokub-mcp.exe"
```

```cmd
:: cmd.exe
claude mcp add bitkub -e BTK_APIKEY=your_api_key -e BTK_SECRET=your_secret_key -- "%USERPROFILE%\go\bin\gokub-mcp.exe"
```

```nu
# NuShell
let gokub = ($env.USERPROFILE | path join go bin gokub-mcp.exe)
claude mcp add bitkub -e BTK_APIKEY=your_api_key -e BTK_SECRET=your_secret_key -- $gokub
```

- Add `-s user` to make it global across all projects (default scope is project-local `.mcp.json`).
- It runs over **stdio** by default — no extra flags. Verify with `/mcp` in a session.

### 4️⃣ Register the MCP server in Codex

```bash
codex mcp add gokub \
  --env BTK_APIKEY=your_api_key \
  --env BTK_SECRET=your_secret_key \
  -- "$(go env GOPATH)/bin/gokub-mcp"
```

Windows:

```powershell
# PowerShell
codex mcp add gokub `
  --env BTK_APIKEY=your_api_key `
  --env BTK_SECRET=your_secret_key `
  -- "$env:USERPROFILE\go\bin\gokub-mcp.exe"
```

```cmd
:: cmd.exe
codex mcp add gokub ^
  --env BTK_APIKEY=your_api_key ^
  --env BTK_SECRET=your_secret_key ^
  -- "%USERPROFILE%\go\bin\gokub-mcp.exe"
```

```nu
# NuShell
let gokub = ($env.USERPROFILE | path join go bin gokub-mcp.exe)
codex mcp add gokub --env BTK_APIKEY=your_api_key --env BTK_SECRET=your_secret_key -- $gokub
```

…or edit `~/.codex/config.toml` directly:

```toml
[mcp_servers.gokub]
command = "/absolute/path/to/gokub-mcp"
args = []

[mcp_servers.gokub.env]
BTK_APIKEY = "your_api_key"
BTK_SECRET = "your_secret_key"
```

Verify with `/mcp` inside Codex.

### 5️⃣ Install the trading playbook plugin (skill)

The tools are the _hands_; the **`bitkub-trade`** plugin is the _brain_ — the strategy
playbook + guardrails. The repo doubles as a plugin marketplace for both clients:

```bash
# Claude Code
/plugin marketplace add dvgamerr-app/gokub-mcp
/plugin install bitkub-trade@gokub-mcp

# Codex
codex plugin marketplace add dvgamerr-app/gokub-mcp
codex plugin add bitkub-trade@gokub-mcp
```

See [`plugins/bitkub-trade`](plugins/bitkub-trade/README.md) for details.

## 🐳 Docker

Runs the server in **stateless Streamable HTTP mode** (good for a shared/remote server; for a local
client that spawns the binary over stdio, use the native build above):

```bash
docker build -t gokub-mcp .
docker run --rm -p 8080:8080 \
  -e BTK_APIKEY=your_api_key \
  -e BTK_SECRET=your_secret_key \
  gokub-mcp
```

Then point a Streamable HTTP client at `http://localhost:8080/mcp`. Override the port with
`-e PORT=9000 -p 9000:9000`.

> The build fetches Go deps from the module proxy (needs internet). For an offline /
> hermetic build, run `go mod vendor` first and build with `-mod=vendor`.

## 🎮 Usage

### Standard input/output mode

This is the default transport for locally registered Claude Code and Codex clients:

```bash
go run .
```

### Streamable HTTP Server Mode

```bash
# Default port 3000
go run . -serv

# Custom port
PORT=9000 go run . -serv
```

<details>
<summary>📡 Server Endpoints</summary>

> Default port is **3000** (override with `PORT`). Docker image defaults to 8080.

| Endpoint                    | Purpose                | Method |
| --------------------------- | ---------------------- | ------ |
| `http://localhost:3000/mcp` | Stateless MCP requests | POST   |

</details>

## 🛠️ Available Tools

### Native trade analysis (no client scripts)

Call `analyze_market_trades` with `trend_resolution: 240`, `entry_resolution: 15`,
`target_net_percent: 2`, and `risk_percent: 2` to scan every liquid exchange-only THB
pair. It checks closed fresh candles, regime/EMA, relative strength, ATR, entry
signals, available THB, fees, pending orders and journal positions. Results include
all pairs, explicit rejection/error reasons and fee/spread-aware plans. It never
places orders. Check `complete` and `analysis_error_count` before concluding that
all pairs were analyzed successfully.

The summary shows current signals and scans every completed entry candle back
through the previous trend-interval boundary. Each row's `recent_entry_signals`
lists earlier signals newest first, with type, candle close time, close price,
and volume ratio. `recent_entry_signal` still contains the latest earlier signal
for existing callers. Earlier signals are for review only. Only the latest
completed entry candle can qualify a trade.

For individual steps, use `get_market_screener(exchange_only=true, limit=0)` to
return every passing pair, and `get_historical_candles(..., closed_only=true)` to
exclude forming candles and fill no-trade gaps with the previous close and zero
volume. Filled bars carry `synthetic: true` (also a CSV column); `history_metadata`
records the last actual candle and filled count. Duplicate timestamps keep the last
API update without adding volumes. The analyzer blocks entry on zero-volume bars;
unavailable/out-of-window source data still errors. Completed candles are now the
default; request `closed_only=false` explicitly for forming candles. Supply the same
`as_of` Unix timestamp to align separate requests. Multi-symbol history fails explicitly
if any requested symbol is unavailable.

**42 tools** covering the full long-only swing-trading workflow (screen → analyze →
size → place → manage → log).

<details open>
<summary><b>Foundation</b> (7)</summary>

`get_wallet_balance` · `get_ticker` · `get_market_depth` · `get_my_open_orders` ·
`get_symbols` · `get_symbol_rules` · `get_fee_schedule`

</details>

<details>
<summary><b>Market & Liquidity</b> (5)</summary>

`calculate_spread` · `calculate_liquidity_depth` · `get_market_screener` ·
`get_historical_candles` · `extract_close_prices`

</details>

<details>
<summary><b>Indicators</b> (6)</summary>

`calculate_ema` · `calculate_roc` · `calculate_atr` · `calculate_rsi` ·
`check_market_regime` · `analyze_chart`

</details>

<details>
<summary><b>Entry Signals</b> (3)</summary>

`detect_breakout_signal` · `detect_pullback_signal` · `calculate_relative_strength_rank`

</details>

<details>
<summary><b>Position & Risk</b> (3)</summary>

`calculate_position_size` · `validate_trade_setup` · `round_to_exchange_rules`

</details>

<details>
<summary><b>Order Management</b> (4)</summary>

`place_limit_order` · `place_stop_limit_order` · `cancel_order` · `get_order_status`

</details>

<details>
<summary><b>Trade Management</b> (4)</summary>

`check_trade_pnl` · `calculate_trailing_stop` · `check_exit_signals` ·
`client_side_stop_worker` _(Bitkub has no native stop/OCO — client-side trigger)_

</details>

<details>
<summary><b>Logging & Performance</b> (4)</summary>

`log_trade_entry` · `log_trade_exit` · `calculate_expectancy` · `get_trade_history`
_(flat-file journal `trades.json`, override with `TRADES_FILE`)_

</details>

<details>
<summary><b>Helpers</b> (5)</summary>

`get_market_overview` · `simulate_trade` · `backtest_signals` · `pnl_with_fees` · `calculate_capm`

`calculate_capm` is an assumption-based asset-pricing calculator, not a chart forecast.

</details>

### Analysis semantics and historical evaluation

- Prefer completed OHLCV candles for `check_market_regime`. Wilder ADX requires
  at least 28 candles; price-only and close-only inputs remain supported with
  `adx_available=false`. OHLC regimes require ADX ≥25, matching +DI/-DI direction
  and net price direction; up-bar counts cannot bypass weak ADX. The legacy
  close-only assessment is explicitly marked `method=close_only_fallback`. Regime
  scores are heuristic scores, not win probabilities.
- Indicator and signal outputs preserve price precision. EMA output preserves its
  input-aligned array; ignore warmup zeros before `valid_from_index`. It exposes
  `trend_available`; exactly one seeded EMA has no trend.
  Flat-price RSI is defined as 50 (neutral).
- Malformed OHLC ranges, non-positive prices and invalid timestamps fail explicitly.
  Timestamps are optional for existing indicator callers; when supplied they must
  be present on every row, increasing and on a regular grid. Signal callers must
  supply completed candles; breakout requires volume, pullback/exit require open
  and volume. Synthetic latest bars cannot confirm entries or exit decisions.
- Pullback requires a preceding decline, bullish price recovery and rising RSI in
  the configured bounce zone. A candle merely closing near its high is insufficient.
- Relative-strength ranking requires benchmark data. `top3` remains the absolute
  ROC ranking; `relative_roc` and `outperforms_benchmark` are separate. The native
  workflow requires both top-three rank and outperformance (the benchmark itself
  is allowed), and uses one cutoff for all candle requests. Direct price arrays
  must be aligned by the caller before ranking.
- The native 2–6% volatility gate always uses **daily ATR(14)**, independent of the
  selected trend timeframe. `daily_atr` is the gate input; `trend_atr` and
  `entry_atr` retain their own timeframe meanings. Stale actual source candles
  block analysis even if synthetic bars fill the grid.
- `check_exit_signals` returns an error when data cannot support an exit decision,
  including insufficient history and a latest bar with no actual trades.

Call `backtest_signals(candles, resolution, as_of, strategy="breakout")` with
221–10000 timestamped completed OHLCV candles. It uses 220 candles for warmup,
then evaluates fixed rules in up to three default chronological
folds with expanding history. Optional inputs: `folds` (1–10), `fee_percent`
(per side, default 0.25), `slippage_percent` (per side including spread, default
0.1), and `reward_risk` (gross distance ratio, default 2).

Signals use prior candles only. Simulated entries fill at the next actual open;
stops gap to the open, and a candle touching both stop and target counts as a stop.
Folds close remaining positions only on an actual final bar. A no-trade tail
leaves `unresolved_positions` and `complete=false`, without looking ahead to choose
an earlier exit. Outputs include
trade records, per-fold and total win rates, approximate Wilson intervals, average
net returns/R, equal-notional profit factor, and explicitly hypothetical
full-notional closed-trade compounded returns/drawdown. They do not measure
intratrade or live-portfolio drawdown.
No trades produces null rates, not evidence of accuracy. This evaluates entry
signals only: it does not reproduce the live multi-symbol regime/ranking/ATR gate,
portfolio sizing, exchange rounding or limit-order fills. It performs no parameter
optimization and does not establish calibrated prediction probabilities.

Supported fixed-rule experiments: `breakout`, `pullback`, `macd_cross` (12/26/9),
`supertrend_flip` (10/3), `bollinger_breakout` (20/2), and `ema_crossover` (20/50).
Chart crossover experiments use 1.5×ATR14 initial stops and the same costs/fill/target
model. They do not become live-entry conditions automatically.

`backtest_signals` accepts `exit_mode=fixed_target` (default, existing 2R rule)
or `exit_mode=atr_trailing`. Trailing mode disables the fixed target and ratchets
the stop to completed close minus 2×ATR14, effective from the next candle only.
It never lowers the initial stop. Trade `stop` and net R retain initial risk;
`final_stop` reports the last active stop. `reward_risk` applies only to fixed targets.
Gap stops, costs, synthetic-bar handling and fold-end liquidation still apply.

`exit_mode=scaled_trailing` adds staged exit management: a net +1R completed close
raises the next candle's stop to break-even including fees and exit slippage.
A net +2R completed close schedules a 50% sale at the next actual traded open;
the remaining half uses 2×ATR14 trailing thereafter. R retains initial net stop risk.
`partial_exit` records the half-sale fill; `exit` remains the final remainder fill
and `net_return_percent` weights both legs. Pending half-sales survive synthetic
bars; an opening stop gap exits the position before a half-sale. This is exit
management only, not enforcement of the full BTC/4H/daily/1%-risk/60%-cash profile.
Implementation constraints and acceptance checks are in
[the Low-risk plan](docs/low-risk-plan.md).

For the full simulated policy, call `backtest_signals(profile="low_risk",
symbol="btc_thb", resolution=240, initial_equity_thb=100000, daily_candles=...,
candles=..., as_of=...)`. Breakout is the default; pullback is also supported.
Supply at least 220 completed daily candles before entry evaluation. The profile
uses only daily bars closed before each entry: daily UPTREND/EMA200/EMA50,
daily ATR 2–6%, 4H RSI>50 and volume confirmation must pass the existing validator.
Initial stop is the lowest prior 20-bar 4H low. Position cost is capped at 40%
of current closed equity and sized for at most 1% planned initial net-stop loss.
It requires one fold, uses scaled trailing, and stops entering after three losses
in a Bangkok calendar day. `portfolio` reports allocated-equity results separately
from full-notional `stats`; `allocation_percent` records each trade's allocation.
`portfolio.rejected_entries` identifies failed gates. The cash floor is checked at
entry, not continuously rebalanced. Gap fills can exceed the planned risk budget.
Unresolved positions and their partial proceeds are excluded from closed-equity
metrics. Exchange rounding, min-order rules and live worker operation still need
the existing live workflow; this simulator neither places orders nor arms stops.

Public BTC replay through September 20, 2026: the 4H breakout candidate fails the
daily UPTREND gate. Low-risk therefore takes no trades and retains 100,000 THB
starting cash. This intentionally differs from the hourly chart experiments and
does not establish that the policy has the lowest future loss probability.

`profile="high_risk"` is a BTC-only single-position historical experiment using
1H `candles`, 4H `trend_candles` and `daily_candles`, with the same positive
`initial_equity_thb` and one-fold requirement. It caps planned fee/slippage-aware
initial risk at 3%, permits up to 100% position cost, and pauses after two losses
per Bangkok day. The 4H regime must be UPTREND or SIDEWAYS with close above EMA50;
1H RSI must be 45–75. Daily ATR 2–6%, volume confirmation, approximate trailing
24H THB volume >=5M and absolute 24H change <=20% remain required. The validator's
explicit `risk_profile="high_risk"` permits SIDEWAYS; its standard default is unchanged.
Initial stop uses the tighter prior 20-hour low or entry minus 1.5×ATR14.
The high-risk default is now `exit_mode="trend_hold"`, with `exit_signal="macd_cross"`:
require the selected indicator's bullish state before entry; hold the full position
and retain the initial emergency stop until a completed candle confirms bearish
exit, then sell next traded open. No break-even move, partial target, trailing or
3R exit applies in this mode. This accepts more unrealized-profit giveback while
retaining the planned initial risk ceiling. Low-risk defaults remain unchanged.

The previous policy remains available with explicit `exit_mode="scaled_trailing"`.
In that mode, a net +1R close raises the next bar's stop to cost-aware break-even. A net 2R half-target is
calculated from initial risk at entry and fills intrabar; if stop and target are
both touched, the stop wins and no half-sale is credited. Half-target fills include
adverse slippage; gap-up fills are capped at the target. The remainder trails at
1.5×ATR14 or exits next open after a net +3R close.
No leverage, alternate-coin ranking or concurrent multi-symbol portfolio is modeled.

Exact September 17 00:00–September 20 00:00, 2026 Bangkok replay: all six existing
entry strategies take **zero trades**, so starting equity 100,000 THB stays unchanged.
Breakout signals fail RSI<=75; the other signal candidates fail 4H EMA50, with
one Bollinger signal also failing RSI. These gates were not removed to manufacture
a historical win. The profitable synthetic test verifies management code only;
it is not evidence of a BTC profit in this window. The historical selection is
in-sample and does not prove future profitability.

`profile="high_risk"` now defaults to `strategy="trend_confirmation"` and
`exit_mode="trend_hold"`. Explicit breakout/pullback/chart strategies remain
available. Low-risk and unprofiled defaults are unchanged.

Trend confirmation uses a distinct 4H event: a completed traded candle closes
above EMA50 after the preceding traded close was at or below EMA50. During the
next 4H interval, require a completed green 1H candle with a higher close than
its predecessor, above the reclaimed EMA50, plus all existing risk/volume/RSI/
liquidity validation and bullish exit-indicator state. The event expires on the
next 4H close and permits only one filled entry, even after a stop. Blocked entries
do not consume the event. Future/forming or synthetic trend candles cannot arm it.

`trade.entry_signal="4h_ema50_reclaim"` identifies this event and
`entry_signal_at` records its 4H closing time. `entry_at` is execution after
the later 1H confirmation closes. No date, price or desired return is hardcoded
in the trading rule. Volume recovery alone, stale breakouts and repeated
eligibility flips cannot create a new event. The former filter-transition and
six-detector-union definitions of trend_confirmation are retired.

Development-sample BTC results with 0.25% fees and 0.1% adverse slippage per side:

| Bangkok evaluation window (2026) |  default trend_hold | explicit scaled_trailing |
| -------------------------------- | ------------------: | -----------------------: |
| September 17–19                  | +3.8094%, one trade |      +1.9510%, one trade |
| September 20–23                  | 0%, no new 4H event |      0%, no new 4H event |
| September 17–23                  | +3.8094%, one trade |      +1.9510%, one trade |

The actual 4H reclaim closed September 18 12:00 (close 2,576,000 THB versus
EMA50 about 2,559,763.70). The subsequent 1H confirmation permits entry at
September 18 14:00. Default MACD exit executes September 19 11:00 with the
initial emergency stop unchanged and no partial sale. No new 4H reclaim exists
in the September 20–23 fixture, so the earlier short-timeframe breakout losses
are not entries under this new macro-event strategy. Explicit breakout strategies
can still produce losing trades; those outcomes have not been removed from their rules.

Default-mode net returns at 0.2%/0.3% slippage per side are +3.6020%/+3.3950% on
September 17–19. Tests retain exact source-event/execution timestamps and risk
budgets, reject future/forming, expired and synthetic events, require 1H confirmation,
and prove a stopped position cannot re-enter on the same still-eligible event.
These are development checks on the requested historical sample, **not pristine
out-of-sample validation or proof of future profitability**. This rule change
does not imply the earlier filter-only signal was valid. The coincident prior
profit figure is not evidence for the new event definition.
Verification: 226 tests pass; vet/build/diff checks pass. The isolated MCP stdio
probe verifies the new high-risk defaults, actual 4H source timestamp, 1H execution,
MACD exit, planned risk cap, cost sensitivity and both requested/neighboring windows.
An independent EMA tool calculation on all stored 4H closes confirms the September
18 12:00 reclaim and no new September 20–23 reclaim. No live order was placed and
the connected MCP process has not been replaced by the separately tested binary.

For chart strategies, `exit_mode=bearish_signal` instead waits for the opposite
completed-bar signal: EMA20 crosses below EMA50, MACD crosses below its signal,
Supertrend flips down, or Bollinger crosses below its lower band. The order fills
at the next actual traded open, with costs; pending exits survive synthetic bars.
Initial stop protection stays active, but no trailing stop or fixed target applies.
`exit_signal` selects the exit indicator independently of entry strategy; it defaults
to the entry strategy. Breakout/pullback entries require an explicit chart
`exit_signal` in this mode since they do not define an opposite chart signal.
An opening stop gap takes priority over a pending signal exit. Signal-exit timestamps
are the opening fill time; existing intrabar stop timestamps remain bar-end bounds.

In the same September replay, EMA signal exit first loses 0.9502% on a whipsaw,
then re-enters September 18 at 00:00 and reaches +5.8152% net at the end of
September 19. The second trade closes because the evaluation ends, not because
a bearish crossover appears. Extending through September 23 still produces no
bearish exit for that position (+9.3890% at fold-end). These are retrospective
examples, not a guarantee of selling on September 19 or of future profits.

Checking through September 20: MACD confirms bearish on September 19 at 11:00
Asia/Bangkok; Supertrend and Bollinger confirm on September 20 at 10:00.
EMA20/50 has no bearish cross in that window. With `strategy=ema_crossover`,
`exit_mode=bearish_signal`, `exit_signal=macd_cross`, the September 18 00:00 entry
exits at September 19 11:00 for +5.0150% net. Including the prior September 17
whipsaw loss, the two-trade compounded return is lower; do not report the winning
trade as the full-period return. These are hourly-bar confirmations and next-open
simulated fills, not a claim of live execution.

Bollinger entry with MACD exit does not reproduce a September 17→19 winning hold:
its September 17 03:00 entry receives an earlier bearish exit the same day,
returning -0.4959% net. A replay must honor that exit rather than retrospectively
holding through it to the later September 19 signal.

Recorded BTC/THB hourly replay through 2026-09-19 (Asia/Bangkok), with 0.25% fees
and 0.1% slippage per side: EMA20/50 enters September 17 at 21:00.
Fixed-target mode exits in the September 18 15:00–16:00 bar for +1.1861% net;
ATR trailing exits in the 21:00–22:00 bar for +2.3742% net. Exit timestamps mark
the end of the triggering bar, not an exact intrabar fill time. The later price
rise does not imply either strategy earned 5%. The public market-data fixture is
`tools/testdata/btc_thb_2026_09_hourly.json`; replay with
`go test ./tools -run TestBacktestBTCSeptemberTrailingReplay -v`.

Call `analyze_chart(candles, resolution, as_of)` with 220–10000 completed timestamped
OHLCV bars for EMA/RSI/ATR/DMI, MACD, Bollinger Bands, Supertrend and anchored VWAP
readings. Default VWAP anchor is the last candle's UTC midnight; optional
`vwap_anchor` must be a covered candle-open timestamp. Uncovered anchors or no
volume return an unavailable VWAP. A daily anchor on daily bars is not meaningful.
Outputs disclose SMA-seeded EMA and ATR initialization differences from TradingView;
these are standard formulas, not a claim of exact platform parity.

Native trade analysis includes these entry-timeframe diagnostics as `chart`, and
requests 1000 trend candles to reduce EMA200 seed sensitivity. Existing risk gates
and exchange rounding remain required. The new indicators do not form an extra
majority-vote confidence score.

See [TradingView research and recorded comparison](docs/tradingview-research.md) for
primary sources, keep/add/defer decisions, numerical conventions and a reproducible
48-case public-market snapshot. It does not establish any universally best indicator.

## 🧠 Trading Playbook (Plugin / Skill)

The tools are the _hands_; the **`bitkub-trade`** plugin is the _brain_ — a playbook
skill that encodes the strategy (screen → regime → relative-strength → ATR → signal →
size → **validate gate** → round → place → manage → log) and the hard guardrails
(≤2% risk/trade, long-only, no entry unless `can_trade=true`, client-side stop, fee-aware net-profit targets).

→ Install it in [step 5 of Installation](#-installation). Details:
[`plugins/bitkub-trade`](plugins/bitkub-trade/README.md).

## ⚙️ Configuration

### 🔐 Environment variables

| Variable      | Required                   | Purpose                                                        |
| ------------- | -------------------------- | -------------------------------------------------------------- |
| `BTK_APIKEY`  | for trading/wallet         | Bitkub API key                                                 |
| `BTK_SECRET`  | for trading/wallet         | Bitkub API secret                                              |
| `PORT`        | no (default `3000`)        | Streamable HTTP port (`-serv` mode)                            |
| `TRADES_FILE` | no (default `trades.json`) | trade-journal file path                                        |
| `LOG_FORMAT`  | no (default JSON)          | Set to `text` for console-friendly logs                        |
| `LOG_LEVEL`   | no (default `info`)        | `trace`, `debug`, `info`, `warn`, `error`, `fatal`, or `panic` |

Pass keys when you register the MCP server (see [Installation](#-installation) steps 3–4) —
that's preferred over a committed `.env`. Public market-data tools work without keys;
wallet/order tools need them.

> ⚠️ Keep secrets in env vars / your client config, never commit `.env` (it's gitignored).

<details>
<summary><b>🤖 Remote Streamable HTTP config</b></summary>

If your MCP client accepts a remote server URL, point it at the Streamable HTTP endpoint:

```json
{
  "mcpServers": {
    "gokub": { "type": "http", "url": "http://localhost:3000/mcp" }
  }
}
```

For **Claude Code / Codex**, prefer `claude mcp add` / `codex mcp add` (stdio) above.

</details>

## 🧪 Development and verification

```bash
go mod verify
go test ./...
go vet ./...
go build ./...
```

The default test suite is deterministic and excludes `tools/get_historical_candles_live_test.go`.
The opt-in `live` build tag calls public Bitkub market-data endpoints and should only be
used intentionally. Do not run authenticated wallet or order flows as automated tests
against real credentials.

## 📁 Project Structure

```
gokub-mcp/
├── 📄 main.go                      # MCP Server entry point (Streamable HTTP) + tool registration
├── 🐳 Dockerfile                   # Streamable HTTP server image
├── 📂 tools/                       # 40 MCP tools (+ unit tests)
├── 📂 prompts/                     # trading_strategy, market_analysis prompts
├── 📂 resources/                   # bitkub://symbols, bitkub://ticker/{symbol}
├── 📂 utils/                       # Utility functions
├── 📂 docs/                        # Project images and supporting documentation
├── 📂 plugins/bitkub-trade/        # bitkub-trade plugin (playbook skill)
│   ├── .claude-plugin/plugin.json  # Claude manifest
│   ├── .codex-plugin/plugin.json   # Codex manifest
│   └── skills/playbook/SKILL.md    # shared trading playbook
├── 📂 .claude-plugin/              # Claude plugin marketplace
└── 📂 .agents/plugins/             # Codex plugin marketplace
```

## 📊 API Rate Limits

| Category              | Rate Limit      | Note                    |
| --------------------- | --------------- | ----------------------- |
| 📈 Market Data        | 100 req/sec     | Public endpoints        |
| 💱 Trading Operations | 150-200 req/sec | Authenticated endpoints |

> 📚 [Bitkub API Docs](https://github.com/bitkub/bitkub-official-api-docs) สำหรับข้อมูลเพิ่มเติม

## 🚀 Roadmap

### ✅ Completed

- [x] Bitkub API golang library + MCP Server (Streamable HTTP + stdio)
- [x] **40 trading tools** — foundation, indicators, entry signals, risk, orders, management, logging, native market analysis
- [x] Risk-based position sizing + pre-trade `validate_trade_setup` gate
- [x] Client-side stop worker (Bitkub has no native stop/OCO)
- [x] Trade journal + expectancy (flat-file `trades.json`)
- [x] **`bitkub-trade` playbook plugin** — installable in Claude Code & Codex

### 🚧 In Progress / Next

- [ ] `git push` the plugin so the marketplaces resolve from GitHub
- [ ] Optional MCP prompts/resources for non-Claude/Codex clients
- [ ] Backtesting over OHLCV history

### 🎯 Planned Features

- [ ] Rebalancing / Grid strategy presets
- [ ] Docker image + WebSocket real-time data

## 📚 References

🔧 [**Official MCP Go SDK**](https://github.com/modelcontextprotocol/go-sdk)

💎 [**Go-Bitkub SDK**](https://github.com/dvgamerr-app/go-bitkub)

📖 [**Bitkub Official API Docs**](https://github.com/bitkub/bitkub-official-api-docs)

🤖 [**MCP 2026-07-28 Specification**](https://modelcontextprotocol.io/specification/2026-07-28)

## 👥 Community

<div align="center">

[![Discord](https://img.shields.io/badge/Discord-Join%20Our%20Server-7289DA?style=for-the-badge&logo=discord&logoColor=white)](https://discord.gg/QDccF497Mw)

**Join our community to discuss, get help, and share your trading strategies!**

**Made with ❤️ by [dvgamerr-app](https://github.com/dvgamerr-app)**

⭐ Star this repo if you find it helpful!

[Report Bug](https://github.com/dvgamerr-app/gokub-mcp/issues) • [Request Feature](https://github.com/dvgamerr-app/gokub-mcp/issues) • [Contribute](https://github.com/dvgamerr-app/gokub-mcp/pulls)

</div>
