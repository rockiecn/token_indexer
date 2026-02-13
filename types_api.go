package main

// OpenOcean响应结构（BSC和Base共用）
type ooResponse struct {
	Code    int     `json:"code"`
	Message string  `json:"message"`
	Data    []Token `json:"data"`
}
