package roma_api_go

import (
	"encoding/json"
	"strings"
)

func toLowercaseJSON(data interface{}) (map[string]interface{}, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(jsonData, &result); err != nil {
		return nil, err
	}

	lowercaseResult := make(map[string]interface{})
	for k, v := range result {
		lowercaseResult[strings.ToLower(k)] = v
	}
	return lowercaseResult, nil
}

func fromLowercaseJSON(data map[string]interface{}, target interface{}) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return json.Unmarshal(jsonData, target)
}
