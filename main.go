package main

import (
	"log"
	"os"

	"github.com/DTWasTaken/wanki/internal/core"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load(".env")
	wkApiKey := os.Getenv("WANIKANI_API_KEY")
	if wkApiKey == "" {
		log.Fatal("WANIKANI_API_KEY env variable is not set")
	}

	startLevel, endLevel, err := core.ParseArguments()
	if err != nil {
		log.Fatal(err)
	}

	err = core.ProcessLevels(startLevel, endLevel, wkApiKey)
	if err != nil {
		log.Fatal(err)
	}
}