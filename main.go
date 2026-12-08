package main

import (
	"encoding/json"
	"strings"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"

	"github.com/joho/godotenv"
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

func createClozeDeletion(vocab, sentence string) string {
	replacement := "{{c1::" + vocab + "}}"
	escapedVocab := regexp.QuoteMeta(vocab)
	result := regexp.MustCompile(escapedVocab).ReplaceAllString(sentence, replacement)
	return result
}

func sanitizeText(text string) string {
	// Remove HTML-like tags from Wanikani mnemonics
	re := regexp.MustCompile(`<[^>]*>`)
	cleaned := re.ReplaceAllString(text, "")
	
	// Convert line breaks to <br> tags for HTML compatibility
	return strings.ReplaceAll(cleaned, "\n", "<br>")
}

func formatCSVLine(sentence, cloze, en, characters, primaryMeaning, primaryReading, meaningMnemonic, readingMnemonic, partsOfSpeech string, resourceID, level int, sentenceIndex int) string {
	// Sanitize mnemonic fields for HTML line breaks
	sanitizedMeaningMnemonic := sanitizeText(meaningMnemonic)
	sanitizedReadingMnemonic := sanitizeText(readingMnemonic)
	
	// Create unique sort field using characters + sentence index
	sortField := characters + fmt.Sprintf("%d", sentenceIndex)
	
	tags := fmt.Sprintf("WKID:%d WKLevel:%d", resourceID, level)
	return fmt.Sprintf("%s;%s;%s;;%s;%s;%s;%s;%s;%s;%s;%s;%s", 
		sortField, sentence, cloze, en, characters, primaryMeaning, primaryReading, primaryMeaning, sanitizedMeaningMnemonic, sanitizedReadingMnemonic, partsOfSpeech, tags)
}

func main() {
	// Parse command line arguments
	if len(os.Args) < 2 {
		log.Fatal("Usage: main <level> [level2]\nExample: main 5 (fetches level 5 only)\n         main 3 5 (fetches levels 3-5)")
	}

	godotenv.Load(".env")
	wkApiKey := os.Getenv("WANIKANI_API_KEY")
	if wkApiKey == "" {
		log.Fatal("WANIKANI_API_KEY env variable is not set")
	}

	// Parse the level arguments
	startLevel, err := strconv.Atoi(os.Args[1])
	if err != nil {
		log.Fatal("Invalid level argument:", err)
	}

	var endLevel int
	if len(os.Args) == 3 {
		// Range specified
		endLevel, err = strconv.Atoi(os.Args[2])
		if err != nil {
			log.Fatal("Invalid end level argument:", err)
		}
		if endLevel < startLevel {
			log.Fatal("End level must be >= start level")
		}
	} else {
		// Single level only
		endLevel = startLevel
	}

	// Validate levels
	if startLevel < 1 || endLevel < 1 {
		log.Fatal("Levels must be positive integers")
	}

	// Create output directory
	err = os.MkdirAll("output", 0755)
	if err != nil {
		log.Fatal("Failed to create output directory:", err)
	}

	// Fetch data for each level separately and create individual files
	for level := startLevel; level <= endLevel; level++ {
		allData, err := GetAllVocabForLevelPaginated(level, wkApiKey)
		if err != nil {
			log.Fatal(err)
		}

		// Create filename for this level
		filename := fmt.Sprintf("output/level_%d.txt", level)

		// Create file
		file, err := os.Create(filename)
		if err != nil {
			log.Fatal(err)
		}
		defer file.Close()

		// Write the required headers
		fmt.Fprintln(file, "#separator:Semicolon")
		fmt.Fprintln(file, "#html:true")
		fmt.Fprintln(file, "#tags:wanki")
		fmt.Fprintln(file, "#tags column:13")
		fmt.Fprintln(file, "#columns:sort;ja;cloze;ja_audio;en;characters;characters_primary_meaning;characters_primary_reading;hint;meaning_mnemonic;reading_mnemonic;parts_of_speech;tags")

		// Write the data lines
		for _, resource := range allData {
			// Get primary meaning and reading
			primaryMeaning := ""
			primaryReading := ""
			if len(resource.Data.Meanings) > 0 && resource.Data.Meanings[0].Primary {
				primaryMeaning = resource.Data.Meanings[0].Meaning
			}
			if len(resource.Data.Readings) > 0 && resource.Data.Readings[0].Primary {
				primaryReading = resource.Data.Readings[0].Reading
			}
			
			// Format parts of speech as comma-separated string
			partsOfSpeech := strings.Join(resource.Data.PartsOfSpeech, ",")

			// Process up to 3 sentences (or all if fewer)
			for i, sentence := range resource.Data.ContextSentences {
				if i >= 3 {
					break
				}
				cloze := createClozeDeletion(resource.Data.Characters, sentence.Ja)
				csvLine := formatCSVLine(
					sentence.Ja, 
					cloze, 
					sentence.En, // Using English from API
					resource.Data.Characters,
					primaryMeaning,
					primaryReading,
					resource.Data.MeaningMnemonic,
					resource.Data.ReadingMnemonic,
					partsOfSpeech,
					resource.ID,
					resource.Data.Level,
					i+1, // sentence index (1-based)
				)
				fmt.Fprintln(file, csvLine)
			}
		}
		
		fmt.Printf("Created %s with %d items\n", filename, len(allData))
	}
}
