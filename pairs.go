package main

import (
	"fmt"
)

// GetMockPairs 为任意链的任意token生成2个标准化的模拟Pair
func GetMockPairs(token Token) []Pair {
	// 根据token地址生成唯一但稳定的Pair地址
	suffix := ""
	if len(token.Contract) >= 8 {
		suffix = token.Contract[len(token.Contract)-8:]
	} else {
		suffix = "12345678"
	}

	// 根据链选择不同的quote token
	var quoteTokenWBNB, quoteTokenUSDT string

	switch token.Chain {
	case "bsc":
		quoteTokenWBNB = "0xbb4CdB9CBd36B01bD1cBaEBF2De08d9173bc095c" // WBNB
		quoteTokenUSDT = "0x55d398326f99059fF775485246999027B3197955" // USDT
	case "base":
		quoteTokenWBNB = "0x4200000000000000000000000000000000000006" // WETH (Base)
		quoteTokenUSDT = "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913" // USDC (Base)
	default:
		quoteTokenWBNB = "0xbb4CdB9CBd36B01bD1cBaEBF2De08d9173bc095c"
		quoteTokenUSDT = "0x55d398326f99059fF775485246999027B3197955"
	}

	// 生成两个标准化的Pair
	pair1 := Pair{
		PairAddress:  fmt.Sprintf("0x1111%s1111", suffix),
		Chain:        token.Chain,
		DEX:          "pancakeswap",
		BaseToken:    token.Contract,
		QuoteToken:   quoteTokenWBNB,
		LiquidityUSD: 500000.00,
		BaseAmount:   10000000.00,
		QuoteAmount:  500.00,
		MarketCap:    1000000.00,
		Source:       "mock",
	}

	pair2 := Pair{
		PairAddress:  fmt.Sprintf("0x2222%s2222", suffix),
		Chain:        token.Chain,
		DEX:          "biswap",
		BaseToken:    token.Contract,
		QuoteToken:   quoteTokenUSDT,
		LiquidityUSD: 250000.00,
		BaseAmount:   5000000.00,
		QuoteAmount:  250.00,
		MarketCap:    1000000.00,
		Source:       "mock",
	}

	return []Pair{pair1, pair2}
}
