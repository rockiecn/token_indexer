package main

import (
	"fmt"
	"log"
	"time"
)

func main() {
	fmt.Println("🚀 启动多链代币索引器（智能采集模式）")
	fmt.Println("==========================================")

	// 1. 初始化数据库
	store, err := NewStore("./data/tokens.db")
	if err != nil {
		log.Fatalf("❌ 数据库初始化失败: %v", err)
	}
	defer store.Close()
	fmt.Println("✅ SQLite数据库已连接")

	// 2. 智能采集：根据数据库状态决定全量还是增量
	fmt.Println("\n📊 检测数据库状态...")

	// 处理BSC链
	processChainSmart(store, "bsc", CollectBSC)

	// 处理Base链
	processChainSmart(store, "base", CollectBase)

	// 3. 显示最终统计
	displayFinalStats(store)

	// 4. 定时增量更新
	fmt.Println("\n==========================================")
	fmt.Println("⏳ 进入定时增量更新模式，每小时检查一次")
	fmt.Println("==========================================")

	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	// 立即执行一次增量检查（10秒后）
	time.AfterFunc(10*time.Second, func() {
		fmt.Println("\n🔍 执行首次增量检查...")
		incrementalCollect(store)
	})

	// 循环等待定时器
	for range ticker.C {
		incrementalCollect(store)
	}
}

// ChainCollector 链采集函数类型
type ChainCollector func() ([]Token, error)

// fullCollectChain 单条链的全量采集
func fullCollectChain(store *Store, chainName string, collector ChainCollector) {
	fmt.Printf("   📡 正在从OpenOcean采集%s链代币...\n", chainName)

	tokens, err := collector()
	if err != nil {
		fmt.Printf("   ❌ %s链采集失败: %v\n", chainName, err)
		return
	}

	fmt.Printf("   ✅ %s链采集到 %d 个代币\n", chainName, len(tokens))

	// 全量更新时，清空原有数据以保持与API完全同步
	if count, _ := store.GetTokenCount(chainName); count > 0 {
		fmt.Printf("   🗑️  清空原有 %d 个代币...\n", count)
		if err := store.ClearChainData(chainName); err != nil {
			fmt.Printf("   ⚠️ 清空数据失败: %v\n", err)
		}
	}

	if err := store.SaveTokens(tokens); err != nil {
		fmt.Printf("   ❌ %s链存储失败: %v\n", chainName, err)
		return
	}

	newCount, _ := store.GetTokenCount(chainName)
	fmt.Printf("   💾 已存储 %d 个%s代币\n", newCount, chainName)

	// 为前10个代币生成模拟Pair
	pairCount := generatePairsForTokens(store, tokens, 10, "全量采集")
	fmt.Printf("   🎯 已生成 %d 个模拟Pair（前10个代币）\n", pairCount)

	// 更新最后采集时间
	store.UpdateLastCollectTime(chainName)
}

// processChainSmart 智能处理单条链：根据数据库状态决定全量还是增量
func processChainSmart(store *Store, chainName string, collector ChainCollector) {
	fmt.Printf("\n📋 处理 %s 链...\n", chainName)

	// 1. 检查是否已有数据
	count, err := store.GetTokenCount(chainName)
	if err != nil {
		fmt.Printf("   ❌ 查询数据库失败: %v\n", err)
		return
	}

	// 2. 检查上次采集时间
	lastTime, _ := store.GetLastCollectTime(chainName)

	if count == 0 {
		// 首次运行：全量采集
		fmt.Printf("   🆕 %s链无数据，执行全量采集\n", chainName)
		fullCollectChain(store, chainName, collector)
	} else {
		// 已有数据：显示状态
		fmt.Printf("   📊 %s链已有 %d 个代币", chainName, count)
		if !lastTime.IsZero() {
			fmt.Printf("（上次采集: %s）", lastTime.Format("01-02 15:04"))
		}
		fmt.Println()

		// 每周执行一次全量同步（用于发现被下架的代币）
		daysSinceLastFull := time.Since(lastTime).Hours() / 24
		if daysSinceLastFull > 7 {
			fmt.Printf("   🔄 距离上次全量已超过7天，执行全量更新...\n")
			fullCollectChain(store, chainName, collector)
		} else {
			// 正常情况：执行增量
			fmt.Printf("   🔍 执行增量检查...\n")
			processChainIncremental(store, chainName, collector)
		}
	}
}

// processChainIncremental 处理单条链的增量更新
func processChainIncremental(store *Store, chainName string, collector ChainCollector) {
	// 1. 从API获取最新代币列表
	newTokens, err := collector()
	if err != nil {
		fmt.Printf("   ❌ %s链采集失败: %v\n", chainName, err)
		return
	}

	// 2. 从数据库获取已存在的代币
	existingTokens, err := store.GetTokensByChain(chainName)
	if err != nil {
		fmt.Printf("   ❌ %s链查询数据库失败: %v\n", chainName, err)
		return
	}

	// 3. 构建已存在代币的map
	existingMap := make(map[string]bool)
	for _, t := range existingTokens {
		key := t.Chain + ":" + t.Contract
		existingMap[key] = true
	}

	// 4. 找出新增的代币
	var addedTokens []Token
	for _, t := range newTokens {
		key := chainName + ":" + t.Contract
		if !existingMap[key] {
			addedTokens = append(addedTokens, t)
		}
	}

	// 5. 如果有新增，处理它们
	if len(addedTokens) > 0 {
		fmt.Printf("   🆕 %s链发现 %d 个新增代币\n", chainName, len(addedTokens))

		// 显示前5个新增代币
		for i, t := range addedTokens {
			if i < 5 {
				fmt.Printf("      [%d] %s (%s) - %s...\n",
					i+1, t.Name, t.Symbol, t.Contract[:15])
			}
			if i == 5 {
				fmt.Printf("      ... 等 %d 个代币\n", len(addedTokens)-5)
				break
			}
		}

		// 存入数据库
		if err := store.SaveTokens(addedTokens); err != nil {
			fmt.Printf("   ❌ %s链存储新增代币失败: %v\n", chainName, err)
			return
		}

		// 获取当前总数
		currentCount, _ := store.GetTokenCount(chainName)
		fmt.Printf("   💾 已存储 %d 个新增%s代币，当前共 %d 个\n",
			len(addedTokens), chainName, currentCount)

		// 为所有新增代币生成模拟Pair
		pairCount := generatePairsForTokens(store, addedTokens, 0, "增量更新")
		fmt.Printf("   🎯 为 %d 个新增代币生成 %d 个模拟Pair\n",
			len(addedTokens), pairCount)
	}

	// 6. 更新最后采集时间
	store.UpdateLastCollectTime(chainName)
}

// incrementalCollect 增量采集所有链
func incrementalCollect(store *Store) {
	startTime := time.Now()
	fmt.Printf("\n📡 [%s] 开始定时增量检查...\n", startTime.Format("15:04:05"))

	bscCount, _ := store.GetTokenCount("bsc")
	baseCount, _ := store.GetTokenCount("base")

	if bscCount > 0 {
		processChainIncremental(store, "bsc", CollectBSC)
	} else {
		fmt.Printf("\n   ⚠️ BSC链无数据，跳过增量检查\n")
	}

	if baseCount > 0 {
		processChainIncremental(store, "base", CollectBase)
	} else {
		fmt.Printf("\n   ⚠️ Base链无数据，跳过增量检查\n")
	}

	fmt.Printf("\n⏱️  定时增量检查完成，总耗时 %v\n", time.Since(startTime))
}

// generatePairsForTokens 为一批代币生成模拟Pair
func generatePairsForTokens(store *Store, tokens []Token, tokenLimit int, scene string) int {
	if len(tokens) == 0 {
		return 0
	}

	if tokenLimit <= 0 || tokenLimit > len(tokens) {
		tokenLimit = len(tokens)
	}

	totalPairs := 0
	successCount := 0

	for i := 0; i < tokenLimit; i++ {
		token := tokens[i]
		pairs := GetMockPairs(token)

		if len(pairs) > 0 {
			if err := store.SavePairs(pairs); err != nil {
				fmt.Printf("      ⚠️ [%d/%d] %s (%s) 存储失败: %v\n",
					i+1, tokenLimit, token.Symbol, token.Chain, err)
			} else {
				successCount++
				totalPairs += len(pairs)
				if scene == "全量采集" {
					fmt.Printf("      ✅ [%d/%d] %s (%s) → 生成 %d 个Pair\n",
						i+1, tokenLimit, token.Symbol, token.Chain, len(pairs))
				}
			}
		}
		time.Sleep(10 * time.Millisecond)
	}

	if scene != "全量采集" && successCount > 0 {
		fmt.Printf("      ✅ 成功为 %d/%d 个代币生成Pair\n", successCount, tokenLimit)
	}

	return totalPairs
}

// displayFinalStats 显示最终统计
func displayFinalStats(store *Store) {
	fmt.Println("\n==========================================")
	fmt.Println("📊 最终统计")
	fmt.Println("==========================================")

	bscCount, _ := store.GetTokenCount("bsc")
	baseCount, _ := store.GetTokenCount("base")
	bscPairs, _ := store.GetPairCount("bsc")
	basePairs, _ := store.GetPairCount("base")

	fmt.Printf("BSC链:  %d 个代币, %d 个Pair\n", bscCount, bscPairs)
	fmt.Printf("Base链: %d 个代币, %d 个Pair\n", baseCount, basePairs)
	fmt.Printf("总计:   %d 个代币, %d 个Pair\n", bscCount+baseCount, bscPairs+basePairs)

	// 显示最后采集时间
	bscTime, _ := store.GetLastCollectTime("bsc")
	baseTime, _ := store.GetLastCollectTime("base")

	if !bscTime.IsZero() {
		fmt.Printf("\n⏰ BSC链最后采集: %s\n", bscTime.Format("2006-01-02 15:04:05"))
	}
	if !baseTime.IsZero() {
		fmt.Printf("⏰ Base链最后采集: %s\n", baseTime.Format("2006-01-02 15:04:05"))
	}

	fmt.Println("==========================================")
}
