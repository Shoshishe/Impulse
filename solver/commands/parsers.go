package commands

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type EventParser struct {
	gameState *GameState
}

func NewEventParser(state *GameState) *EventParser { return &EventParser{gameState: state} }
func (parser *EventParser) ParseEvent(event string) (Event, error) {
	args := strings.Split(event, " ")
	if len(args) < 3 {
		return Event{}, fmt.Errorf("failed to parse event, expected 3 params, got %d", len(args))
	}
	eventTime, err := time.Parse(timeFormat, strings.Trim(args[0], "[]"))
	if err != nil {
		return Event{}, fmt.Errorf("failed to parse eventTime, got %s as value", args[0])
	}
	playerID, err := strconv.Atoi(args[1])
	if err != nil {
		return Event{}, fmt.Errorf("failed to parse userID, got %s as value", args[2])
	}
	eventID, err := strconv.Atoi(args[2])
	if err != nil {
		return Event{}, fmt.Errorf("failed to parse eventID, got %s as value", args[1])
	}

	return Event{ID: EventID(eventID), Timestamp: eventTime, PlayerID: playerID, state: *parser.gameState}, nil
}
func (parser *EventParser) ParseHealthEvent(event string) (HealEvent, error) {
	args := strings.Split(event, " ")
	if len(args) < 4 {
		return HealEvent{}, fmt.Errorf("failed to parse health event, expected 4 args, got %d", len(args))
	}
	nestedEvent, err := parser.ParseEvent(event)
	if err != nil {
		return HealEvent{}, err
	}
	health, err := strconv.Atoi(args[3])
	if err != nil {
		return HealEvent{}, fmt.Errorf("failed to parse health, got %s as value", args[3])
	}
	return HealEvent{Event: nestedEvent, Regen: health}, nil
}
func (parser *EventParser) ParseDmgEvent(event string) (DamageEvent, error) {
	args := strings.Split(event, " ")
	if len(args) < 4 {
		return DamageEvent{}, fmt.Errorf("failed to parse damage event, expected 4 args, got %d", len(args))
	}
	nestedEvent, err := parser.ParseEvent(event)
	if err != nil {
		return DamageEvent{}, err
	}
	dmg, err := strconv.Atoi(args[3])
	if err != nil {
		return DamageEvent{}, fmt.Errorf("failed to parse damage, got %s as value", args[3])
	}
	return DamageEvent{Event: nestedEvent, Dmg: dmg}, nil
}
func (parser *EventParser) ParseNoContinueEvent(event string) (NoContinueEvent, error) {
	args := strings.SplitN(event, " ", 4)
	if len(args) < 3 {
		return NoContinueEvent{}, fmt.Errorf("faield to parse leave event, expected 4 args to be provided got %d", len(args))
	}
	nestedEvent, err := parser.ParseEvent(event)
	if err != nil {
		return NoContinueEvent{}, err
	}
	reason := args[4]
	return NoContinueEvent{Event: nestedEvent, Reason: reason}, nil
}
