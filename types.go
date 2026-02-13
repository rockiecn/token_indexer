package main

// Token 代币数据结构
type Token struct {
	Contract string      `json:"address"`
	Chain    string      `json:"chain"`
	Symbol   string      `json:"symbol"`
	Name     string      `json:"name"`
	Decimals int         `json:"decimals"`
	Logo     string      `json:"icon"`
	Price    interface{} `json:"usd"`
	Source   string      `json:"source"`
}

// Pair 交易对数据结构
type Pair struct {
	PairAddress  string  `json:"pair_address"`
	Chain        string  `json:"chain"`
	DEX          string  `json:"dex"`
	BaseToken    string  `json:"base_token_address"`
	QuoteToken   string  `json:"quote_token_address"`
	LiquidityUSD float64 `json:"liquidity_usd"`
	BaseAmount   float64 `json:"base_token_amount"`
	QuoteAmount  float64 `json:"quote_token_amount"`
	MarketCap    float64 `json:"market_cap"`
	Source       string  `json:"source"`
}
