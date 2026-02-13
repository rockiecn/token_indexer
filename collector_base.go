package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// CollectBase 从OpenOcean获取Base链代币列表
func CollectBase() ([]Token, error) {
	url := "https://open-api.openocean.finance/v3/base/tokenList"

	resp, err := http.Get(url)
	if err != nil {
		return []Token{}, fmt.Errorf("Base链请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return []Token{}, fmt.Errorf("Base链读取失败: %w", err)
	}

	var result ooResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return []Token{}, fmt.Errorf("Base链解析失败: %w", err)
	}

	if result.Code != 200 {
		return []Token{}, fmt.Errorf("Base链API错误: %d %s", result.Code, result.Message)
	}

	for i := range result.Data {
		result.Data[i].Chain = "base"
		result.Data[i].Source = "openocean"
	}

	return result.Data, nil
}
