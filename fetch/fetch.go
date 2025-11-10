package fetch

import (
	"encoding/json"
	"net/http"
	"time"
)

var client *http.Client = &http.Client{
	Timeout: time.Second * 30,
}

func Get[T any](url string) (*T, error) {
	req, reqErr := http.NewRequest(http.MethodGet, url, nil)

	if reqErr != nil {
		return nil, reqErr
	}

	res, err := client.Do(req)

	if err != nil {
		return nil, err
	}

	defer res.Body.Close()

	var data T

	jsonErr := json.NewDecoder(res.Body).Decode(&data)

	if jsonErr != nil {
		return nil, jsonErr
	}

	return &data, nil
}
