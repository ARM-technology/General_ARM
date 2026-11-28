package tools

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const modelsEndpoint = "http LLM Studio models here "

type ModelsResponse struct {
	Data []struct {
		ID string `json:"id"`
	} `json:"data"`
}

func GetModels() ([]string, error) {
	resp, err := http.Get(modelsEndpoint)
	if err != nil {
		return nil, fmt.Errorf("تعذر الاتصال بـ LM Studio: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("استجابة غير متوقعة من الخادم: %d", resp.StatusCode)
	}

	var res ModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, fmt.Errorf("تعذر قراءة بيانات النماذج: %w", err)
	}

	models := make([]string, 0, len(res.Data))
	for _, m := range res.Data {
		models = append(models, m.ID)
	}

	return models, nil
}

func PrintModels() error {
	models, err := GetModels()
	if err != nil {
		return err
	}

	if len(models) == 0 {
		fmt.Println("لا توجد نماذج متاحة حالياً.")
		return nil
	}

	fmt.Println("النماذج المتاحة:")
	for _, id := range models {
		fmt.Println("-", id)
	}

	return nil
}
