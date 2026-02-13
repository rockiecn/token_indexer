package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// Store SQLite存储
type Store struct {
	db *sql.DB
}

// NewStore 创建数据库连接并初始化表
func NewStore(dbPath string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}
	store := &Store{db: db}
	if err := store.init(); err != nil {
		return nil, err
	}
	return store, nil
}

// init 创建tokens表、pairs表和metadata表
func (s *Store) init() error {
	// 创建tokens表 - 使用联合主键，不同链的同地址视为不同代币
	tokensSQL := `CREATE TABLE IF NOT EXISTS tokens (
		contract    TEXT NOT NULL,
		chain       TEXT NOT NULL,
		symbol      TEXT NOT NULL,
		name        TEXT NOT NULL,
		decimals    INTEGER NOT NULL,
		logo        TEXT,
		price       TEXT,
		source      TEXT,
		updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (contract, chain)
	);`

	// 创建pairs表
	pairsSQL := `CREATE TABLE IF NOT EXISTS pairs (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		pair_address    TEXT NOT NULL,
		chain           TEXT NOT NULL,
		dex             TEXT NOT NULL,
		base_token      TEXT NOT NULL,
		quote_token     TEXT NOT NULL,
		liquidity_usd   REAL,
		base_amount     REAL,
		quote_amount    REAL,
		market_cap      REAL,
		source          TEXT,
		created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(pair_address, chain)
	);`

	// metadata表，记录每条链的最后采集时间戳
	metadataSQL := `CREATE TABLE IF NOT EXISTS metadata (
		key         TEXT PRIMARY KEY,
		value       TEXT NOT NULL,
		updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	// 创建索引
	indexSQL := `CREATE INDEX IF NOT EXISTS idx_pairs_base_token ON pairs(base_token);`
	indexSQL2 := `CREATE INDEX IF NOT EXISTS idx_pairs_quote_token ON pairs(quote_token);`

	_, err := s.db.Exec(tokensSQL)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(pairsSQL)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(metadataSQL)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(indexSQL)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(indexSQL2)
	return err
}

// SaveTokens 批量保存代币（INSERT OR IGNORE避免重复）
func (s *Store) SaveTokens(tokens []Token) error {
	if len(tokens) == 0 {
		return nil
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`INSERT OR IGNORE INTO tokens 
		(contract, chain, symbol, name, decimals, logo, price, source, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	insertedCount := 0
	for _, t := range tokens {
		var priceStr string
		switch v := t.Price.(type) {
		case string:
			priceStr = v
		case float64:
			priceStr = fmt.Sprintf("%f", v)
		case int:
			priceStr = fmt.Sprintf("%d", v)
		default:
			priceStr = ""
		}

		result, err := stmt.Exec(
			t.Contract, t.Chain, t.Symbol, t.Name,
			t.Decimals, t.Logo, priceStr, t.Source,
		)
		if err != nil {
			return fmt.Errorf("插入失败 %s:%s - %w", t.Chain, t.Contract, err)
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected > 0 {
			insertedCount++
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	if insertedCount < len(tokens) {
		fmt.Printf("   ℹ️  %s链: %d/%d 个代币已存在，跳过\n",
			tokens[0].Chain, len(tokens)-insertedCount, len(tokens))
	}

	return nil
}

// SavePairs 批量保存Pair数据
func (s *Store) SavePairs(pairs []Pair) error {
	if len(pairs) == 0 {
		return nil
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`INSERT OR REPLACE INTO pairs 
		(pair_address, chain, dex, base_token, quote_token, liquidity_usd, 
		 base_amount, quote_amount, market_cap, source, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, p := range pairs {
		_, err = stmt.Exec(
			p.PairAddress, p.Chain, p.DEX, p.BaseToken, p.QuoteToken,
			p.LiquidityUSD, p.BaseAmount, p.QuoteAmount, p.MarketCap, p.Source,
		)
		if err != nil {
			return fmt.Errorf("插入Pair失败 %s:%s - %w", p.Chain, p.PairAddress, err)
		}
	}

	return tx.Commit()
}

// GetTokensByChain 查询某链所有代币
func (s *Store) GetTokensByChain(chain string) ([]Token, error) {
	rows, err := s.db.Query(`SELECT contract, chain, symbol, name, decimals, 
		COALESCE(logo, ''), COALESCE(price, ''), source 
		FROM tokens WHERE chain = ?`, chain)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tokens []Token
	for rows.Next() {
		var t Token
		var priceStr string
		err := rows.Scan(
			&t.Contract, &t.Chain, &t.Symbol, &t.Name,
			&t.Decimals, &t.Logo, &priceStr, &t.Source,
		)
		if err != nil {
			return nil, err
		}
		t.Price = priceStr
		tokens = append(tokens, t)
	}
	return tokens, nil
}

// GetPairsByToken 查询某个代币的所有Pair
func (s *Store) GetPairsByToken(tokenAddress string) ([]Pair, error) {
	rows, err := s.db.Query(`SELECT 
		pair_address, chain, dex, base_token, quote_token,
		liquidity_usd, base_amount, quote_amount, market_cap, source
		FROM pairs 
		WHERE base_token = ? OR quote_token = ?
		ORDER BY liquidity_usd DESC`, tokenAddress, tokenAddress)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pairs []Pair
	for rows.Next() {
		var p Pair
		err := rows.Scan(
			&p.PairAddress, &p.Chain, &p.DEX, &p.BaseToken, &p.QuoteToken,
			&p.LiquidityUSD, &p.BaseAmount, &p.QuoteAmount, &p.MarketCap, &p.Source,
		)
		if err != nil {
			return nil, err
		}
		pairs = append(pairs, p)
	}
	return pairs, nil
}

// GetTokenCount 获取指定链的代币数量
func (s *Store) GetTokenCount(chain string) (int, error) {
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM tokens WHERE chain = ?", chain).Scan(&count)
	return count, err
}

// GetPairCount 获取指定链的Pair数量
func (s *Store) GetPairCount(chain string) (int, error) {
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM pairs WHERE chain = ?", chain).Scan(&count)
	return count, err
}

// GetLastCollectTime 获取最后采集时间
func (s *Store) GetLastCollectTime(chain string) (time.Time, error) {
	var value string
	err := s.db.QueryRow("SELECT value FROM metadata WHERE key = ?", "last_collect_"+chain).Scan(&value)
	if err == sql.ErrNoRows {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339, value)
}

// UpdateLastCollectTime 更新最后采集时间
func (s *Store) UpdateLastCollectTime(chain string) error {
	now := time.Now().Format(time.RFC3339)
	_, err := s.db.Exec(`INSERT OR REPLACE INTO metadata (key, value, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP)`,
		"last_collect_"+chain, now)
	return err
}

// ClearChainData 清空某条链的所有数据（用于全量同步）
func (s *Store) ClearChainData(chain string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec("DELETE FROM tokens WHERE chain = ?", chain)
	if err != nil {
		return err
	}

	_, err = tx.Exec("DELETE FROM pairs WHERE chain = ?", chain)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// Close 关闭数据库
func (s *Store) Close() error {
	return s.db.Close()
}
