package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
)

type OllamaProvider struct {
	url string
}

func GetOllamaProvider(url string) (*OllamaProvider) {
	return &OllamaProvider{url: url}
}

func (op *OllamaProvider) Chat(_ context.Context, req ChatRequest) (*ChatResponse,error) {
	jsonData, _ := json.Marshal(req)
	resp, err := http.Post(op.url,"application/json",bytes.NewBuffer(jsonData))
	if err != nil {
		return nil,err
	}
	chatResponse := &ChatResponse{}
	decoder := json.NewDecoder(resp.Body)
	decoder.Decode(chatResponse)

	return chatResponse,nil
}



