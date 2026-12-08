package core

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/DTWasTaken/wanki/internal/anki"
	"github.com/DTWasTaken/wanki/internal/wkapi"
)

func ProcessLevels(startLevel, endLevel int, apiKey string) error {
	// Create output directory
	err := os.MkdirAll("output", 0755)
	if err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	// Fetch data for each level separately and create individual files
	for level := startLevel; level <= endLevel; level++ {
		allData, err := wkapi.GetAllVocabForLevelPaginated(level, apiKey)
		if err != nil {
			return err
		}

		// Create filename for this level
		filename := fmt.Sprintf("output/level_%d.txt", level)

		// Create file
		file, err := os.Create(filename)
		if err != nil {
			return err
		}
		defer file.Close()

		// Write the required headers
		anki.WriteAnkiHeaders(file)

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
				cloze := anki.CreateClozeDeletion(resource.Data.Characters, sentence.Ja)
				csvLine := anki.FormatCSVLine(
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
	
	return nil
}

func ParseArguments() (int, int, error) {
	// Parse command line arguments
	if len(os.Args) < 2 {
		return 0, 0, fmt.Errorf("Usage: main <level> [level2]\nExample: main 5 (fetches level 5 only)\n         main 3 5 (fetches levels 3-5)")
	}

	// Parse the level arguments
	startLevel, err := strconv.Atoi(os.Args[1])
	if err != nil {
		return 0, 0, fmt.Errorf("Invalid level argument: %v", err)
	}

	var endLevel int
	if len(os.Args) == 3 {
		// Range specified
		endLevel, err = strconv.Atoi(os.Args[2])
		if err != nil {
			return 0, 0, fmt.Errorf("Invalid end level argument: %v", err)
		}
		if endLevel < startLevel {
			return 0, 0, fmt.Errorf("End level must be >= start level")
		}
	} else {
		// Single level only
		endLevel = startLevel
	}

	// Validate levels
	if startLevel < 1 || endLevel < 1 {
		return 0, 0, fmt.Errorf("Levels must be positive integers")
	}

	return startLevel, endLevel, nil
}