package anki

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

func SanitizeText(text string) string {
	// Remove HTML-like tags from Wanikani mnemonics
	re := regexp.MustCompile(`<[^>]*>`)
	cleaned := re.ReplaceAllString(text, "")

	// Convert line breaks to <br> tags for HTML compatibility
	return strings.ReplaceAll(cleaned, "\n", "<br>")
}

func FormatCSVLine(sentence, cloze, en, characters, primaryMeaning, primaryReading, meaningMnemonic, readingMnemonic, partsOfSpeech string, resourceID, level int, sentenceIndex int) string {
	// Sanitize mnemonic fields for HTML line breaks
	sanitizedMeaningMnemonic := SanitizeText(meaningMnemonic)
	sanitizedReadingMnemonic := SanitizeText(readingMnemonic)

	// Create unique sort field using characters + sentence index
	sortField := characters + fmt.Sprintf("%d", sentenceIndex)

	tags := fmt.Sprintf("WKID:%d WKLevel:%d", resourceID, level)
	return fmt.Sprintf("%s;%s;%s;;%s;%s;%s;%s;%s;%s;%s;%s;%s", 
		sortField, sentence, cloze, en, characters, primaryMeaning, primaryReading, primaryMeaning, sanitizedMeaningMnemonic, sanitizedReadingMnemonic, partsOfSpeech, tags)
}

func CreateClozeDeletion(vocab, sentence string) string {
	replacement := "{{c1::" + vocab + "}}"
	escapedVocab := regexp.QuoteMeta(vocab)
	result := regexp.MustCompile(escapedVocab).ReplaceAllString(sentence, replacement)
	return result
}

func WriteAnkiHeaders(file *os.File) error {
	fmt.Fprintln(file, "#separator:Semicolon")
	fmt.Fprintln(file, "#html:true")
	fmt.Fprintln(file, "#tags:wanki")
	fmt.Fprintln(file, "#tags column:13")
	fmt.Fprintln(file, "#columns:sort;ja;cloze;ja_audio;en;characters;characters_primary_meaning;characters_primary_reading;hint;meaning_mnemonic;reading_mnemonic;parts_of_speech;tags")
	return nil
}