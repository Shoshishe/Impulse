package main

import (
	_ "embed"
	"encoding/json"
	"impulse/solver"
	"impulse/solver/commands"
	"log"
	"slices"
	"strings"
)

//go:embed config.json
var configData string

//go:embed impulse/events
var events string

func main() {
	conf := &solver.DungeonConfig{}
	err := json.NewDecoder(strings.NewReader(configData)).Decode(&conf)
	if err != nil {
		log.Fatalf("Failed to parse json from config file, err: %s", err.Error())
	}

	game := commands.NewGame(commands.NewGameState(conf))
	game.Handle(slices.Collect(strings.Lines(events)))	
}
