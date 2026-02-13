package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// CollectBSC 从OpenOcean获取BSC链代币列表
func CollectBSC() ([]Token, error) {
	url := "https://open-api.openocean.finance/v3/bsc/tokenList"

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("BSC链请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("BSC链读取失败: %w", err)
	}

	var result ooResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("BSC链解析失败: %w", err)
	}

	if result.Code != 200 {
		return nil, fmt.Errorf("BSC链API错误: %d %s", result.Code, result.Message)
	}

	for i := range result.Data {
		result.Data[i].Chain = "bsc"
		result.Data[i].Source = "openocean"
	}

	return result.Data, nil
}
