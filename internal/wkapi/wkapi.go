package wkapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

const API_BASE_URL string = "https://api.wanikani.com/v2/"
const API_REVISION string = "20170710"

type WKCollection struct {
	Object		string      `json:"object"`
	URL		string      `json:"url"`
	Pages		WKPages     `json:"pages"`
	TotalCount	int         `json:"total_count"`
	Data		[]WKResource `json:"data"`
}

type WKPages struct {
	PerPage     int    `json:"per_page"`
	NextURL     string `json:"next_url"`
	PreviousURL string `json:"previous_url"`
}

type WKResource struct {
	ID              int         `json:"id"`
	Object          string      `json:"object"`
	URL             string      `json:"url"`
	DataUpdatedAt   string      `json:"data_updated_at"`
	Data            WKVocabData `json:"data"`
}

type WKVocabData struct {
	Characters        string             `json:"characters"`
	ContextSentences  []ContextSentence  `json:"context_sentences"`
	Level             int                `json:"level"`
	Meanings          []Meaning          `json:"meanings"`
	MeaningMnemonic   string             `json:"meaning_mnemonic"`
	PartsOfSpeech     []string           `json:"parts_of_speech"`
	Readings          []Reading          `json:"readings"`
	ReadingMnemonic   string             `json:"reading_mnemonic"`
}

type ContextSentence struct {
	En string `json:"en"`
	Ja string `json:"ja"`
}

type Meaning struct {
	Meaning string `json:"meaning"`
	Primary bool   `json:"primary"`
}

type Reading struct {
	Primary bool   `json:"primary"`
	Reading string `json:"reading"`
}

func get(url, apiKey string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Wanikani-Revision", API_REVISION)
	req.Header.Set("Authorization", "Bearer " + apiKey)
	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode == 404 {
		return nil, fmt.Errorf("404: not found")
	}
	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode > 299 {
		return nil, fmt.Errorf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
	}
	if err != nil {
		return nil, err
	}

	return body, nil
}

func GetSubjectByID(id int, apiKey string) ([]byte, error) {
	url := API_BASE_URL + "subjects/" + strconv.Itoa(id)
	return get(url, apiKey)
}

func GetAllVocabForLevelPaginated(level int, apiKey string) ([]WKResource, error) {
	var allData []WKResource
	currentURL := API_BASE_URL + "subjects?types=vocabulary&levels=" + strconv.Itoa(level)
	
	for currentURL != "" {
		data, err := get(currentURL, apiKey)
		if err != nil {
			return nil, err
		}
		
		var collection WKCollection
		err = json.Unmarshal(data, &collection)
		if err != nil {
			return nil, err
		}
		
		// Add this page's data to our collection
		allData = append(allData, collection.Data...)
		
		// Get next URL for pagination
		currentURL = collection.Pages.NextURL
	}
	
	return allData, nil
}

func GetAllVocabForLevelRange(startLevel, endLevel int, apiKey string) ([]WKResource, error) {
	var allData []WKResource
	
	for level := startLevel; level <= endLevel; level++ {
		levelData, err := GetAllVocabForLevelPaginated(level, apiKey)
		if err != nil {
			return nil, err
		}
		allData = append(allData, levelData...)
	}
	
	return allData, nil
}