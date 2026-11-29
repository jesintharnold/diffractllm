package openai

import (
	"diffractllm/internal/core/kinds"
)

type OpenAIModel struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
}

type OpenAIModelList struct {
	Object string        `json:"object"`
	Data   []OpenAIModel `json:"data"`
}

func ToOpenAIModel(m kinds.DiffractLLMModel) OpenAIModel {
	return OpenAIModel{ID: string(m.Provider) + "/" + m.Name, Object: "model", Created: m.Created, OwnedBy: string(m.Provider)}
}

func ToOpenAIModelList(models []kinds.DiffractLLMModel) OpenAIModelList {
	data := make([]OpenAIModel, 0, len(models))
	for _, m := range models {
		data = append(data, ToOpenAIModel(m))
	}
	return OpenAIModelList{Object: "list", Data: data}
}
