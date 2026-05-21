package commands

import (
	"fmt"
	"impulse/solver"
	"strconv"
	"strings"
	"time"
)

type EventID int8

const (
	RegisterEventID EventID = iota + 1
	EnterDungeonEventID
	MonsterKillEventID
	NextFloorEventID
	PrevFloorEventID
	BossFloorEventID
	BossKillEventID
	LeaveFloorEventID
	NoContinueEventID
	RestoreHealthEventID
	DmgEventID
)

// The main game state, should be changed only by appending users to current users map
type GameState struct {
	floors   int
	monsters int
	start    time.Time
	duration time.Duration
}

func NewGameState(conf *solver.DungeonConfig) *GameState {
	return &GameState{
		floors:   conf.Floors,
		monsters: conf.Monsters,
		start:    time.Time(conf.OpenAt),
		duration: conf.Duration * time.Hour,
	}
}

// Event handler is a function which parses the command string and turns it into a strongly-typed command for states to handle
// If state can't handle such a command, it should print impossible move command
type EventHandler func(string)

type Game struct {
	state        *GameState
	currentUsers map[UserID]*User
	handlers     map[EventID]EventHandler
	parser       EventParser
}

const timeFormat = time.TimeOnly

func NewGame(state *GameState) *Game {
	g := &Game{state: state, currentUsers: make(map[UserID]*User), handlers: make(map[EventID]EventHandler), parser: *NewEventParser(state)}
	g.registerHandlers()
	return g
}

// Function, which stores set of predefined handlers in map. Should be invoked in constructor only
func (g *Game) registerHandlers() {
	g.RegisterHandler(RegisterEventID, g.CreateRegistrationCommand())
	g.RegisterHandler(EnterDungeonEventID, g.CreateEnterDungeonCommand())
	g.RegisterHandler(MonsterKillEventID, g.CreateMonsterKillCommand())
	g.RegisterHandler(NoContinueEventID, g.CreateNoContinueCommand())
	g.RegisterHandler(RestoreHealthEventID, g.CreateRestoreHealthCommand())
	g.RegisterHandler(DmgEventID, g.CreateDamageCommand())
	g.RegisterHandler(NextFloorEventID, g.CreateNextFloorCommand())
	g.RegisterHandler(PrevFloorEventID, g.CreatePrevFloorCommand())
	g.RegisterHandler(BossKillEventID, g.CreateBossKillCommand())
	g.RegisterHandler(BossFloorEventID, g.CreateBossFloorCommand())
	g.RegisterHandler(LeaveFloorEventID, g.CreateLeaveCommand())
}

// Register handle is a function to attach handler, which accepts row string, to some event id
// If the handler is not found or timestamp is after game end, main loop will stop and do nothing about it
// silently dropping event
func (g *Game) RegisterHandler(eventID EventID, command EventHandler) {
	g.handlers[eventID] = command
}

// Main loop of the game. Accepts events delimeted by newlines,
// for each of the line invokes it's handler specified by event id.
// Silently drops event if no event id could be parsed or if the event
// happens after game ending
func (g *Game) Handle(args []string) {
	for _, arg := range args {
		arg = strings.TrimSpace(arg)
		splittedArgs := strings.Split(arg, " ")
		if len(splittedArgs) < 3 {
			continue
		}
		commandID, err := strconv.Atoi(splittedArgs[2])
		if err != nil {
			return
		}

		timestamp, err := time.Parse(timeFormat, strings.Trim(splittedArgs[0], "[]"))
		if err != nil {
			return
		}
		if timestamp.After(g.state.start.Add(g.state.duration)) {
			break
		}

		if handler, ok := g.handlers[EventID(commandID)]; ok {
			handler(arg)
		}
	}
	g.LogFinalReport()
}

// Event is the main type of every parametrized commands. This type should be returned by string parsers
// and then passed to respective handlers
type Event struct {
	//Current state of the game. Passed by value to avoid modifications of semi-global state
	state     GameState
	ID        EventID
	Timestamp time.Time
	PlayerID  UserID
}

func NewEvent(state GameState, ID EventID, Timestamp time.Time, PlayerID UserID) *Event {
	return &Event{state: state, ID: ID, PlayerID: PlayerID, Timestamp: Timestamp}
}

type DamageEvent struct {
	Event
	Dmg int
}
type HealEvent struct {
	Event
	Regen int
}
type NoContinueEvent struct {
	Event
	Reason string
}

// We ensure that every state has a reference to it's context (e.g. user), passed to it by a constructor
// Every UserState has methods attached to them based on what can it do. E.g. initial state implements
// Registration handler and no other interfaces. Logging impossible moves if someone tries to invoke
// any other method is the responsibility of the callee
type UserState interface{ Owner() *User }

// This block of code represents interfaces for state action. If a state can't process such a command, it doesn't
// implement such an interface. To handle transitions this command returns next state

type BossKillHandler interface {
	HandleBossKillCommand(Event) UserState
}
type RegistrationHandler interface {
	HandleRegistrationCommand(Event) UserState
}
type EnterDungeonHandler interface {
	HandleEnterDungeon(Event) UserState
}
type MonsterKillHandler interface {
	HandleMonsterKill(Event) UserState
}
type LeaveHandler interface {
	HandleLeaveCommand(Event) UserState
}
type PrevFloorHandler interface {
	HandlePrevFloorCommand(Event) UserState
}
type NextFloorHandler interface {
	HandleNextFloorCommand(Event) UserState
}
type EnterBossFloorHandler interface {
	HandleBossFloorCommand(Event) UserState
}
type RestoreHealthHandler interface {
	HandleRestoreHealth(HealEvent) UserState
}
type DamageHandler interface {
	HandleDamage(DamageEvent) UserState
}
type NoContinueHandler interface {
	HandleNoContinue(NoContinueEvent) UserState
}

// This block of code represents pair of function-like adapters
// (Event handlers, which accept string and call parser and strongly typed funciton
// which accepts event). Separating event handlers which accept string from
// methods that accept events makes testing easier by moving away from string format

func (g *Game) CreateRegistrationCommand() EventHandler {
	return func(arg string) {
		ev, err := g.parser.ParseEvent(arg)
		if err != nil {
			return
		}
		g.HandleRegistration(ev)
	}
}

func (g *Game) HandleRegistration(ev Event) {
	user := g.GetOrCreate(ev.PlayerID)
	if handler, ok := user.state.(RegistrationHandler); ok {
		user.state = handler.HandleRegistrationCommand(ev)
	} else {
		printImpossibleMove(&ev)
	}
}

func (g *Game) CreateEnterDungeonCommand() EventHandler {
	return func(arg string) {
		ev, err := g.parser.ParseEvent(arg)
		if err != nil {
			return
		}
		g.HandleEnterDungeon(ev)
	}
}

func (g *Game) HandleEnterDungeon(ev Event) {
	user := g.GetOrCreate(ev.PlayerID)
	if handler, ok := user.state.(EnterDungeonHandler); ok {
		user.state = handler.HandleEnterDungeon(ev)
	} else {
		printImpossibleMove(&ev)
	}
}

func (g *Game) CreateMonsterKillCommand() EventHandler {
	return func(arg string) {
		ev, err := g.parser.ParseEvent(arg)
		if err != nil {
			return
		}
		g.HandleMonsterKill(ev)
	}
}

func (g *Game) HandleMonsterKill(ev Event) {
	user := g.GetOrCreate(ev.PlayerID)
	if killer, ok := user.state.(MonsterKillHandler); ok {
		user.state = killer.HandleMonsterKill(ev)
	} else {
		printImpossibleMove(&ev)
	}
}

func (g *Game) CreateBossKillCommand() EventHandler {
	return func(arg string) {
		ev, err := g.parser.ParseEvent(arg)
		if err != nil {
			return
		}
		g.HandleBossKill(ev)
	}
}

func (g *Game) HandleBossKill(ev Event) {
	user := g.GetOrCreate(ev.PlayerID)
	if killer, ok := user.state.(BossKillHandler); ok {
		user.state = killer.HandleBossKillCommand(ev)
	} else {
		printImpossibleMove(&ev)
	}
}

func (g *Game) CreateLeaveCommand() EventHandler {
	return func(arg string) {
		ev, err := g.parser.ParseEvent(arg)
		if err != nil {
			return
		}
		g.HandleLeave(ev)
	}
}

func (g *Game) HandleLeave(ev Event) {
	user := g.GetOrCreate(ev.PlayerID)
	if leaver, ok := user.state.(LeaveHandler); ok {
		user.state = leaver.HandleLeaveCommand(ev)
	} else {
		printImpossibleMove(&ev)
	}
}

func (g *Game) CreateNoContinueCommand() EventHandler {
	return func(arg string) {
		ev, err := g.parser.ParseNoContinueEvent(arg)
		if err != nil {
			return
		}
		g.HandleNoContinue(ev)
	}
}

func (g *Game) HandleNoContinue(ev NoContinueEvent) {
	user := g.GetOrCreate(ev.PlayerID)
	if stopper, ok := user.state.(NoContinueHandler); ok {
		user.state = stopper.HandleNoContinue(ev)
	}
}

func (g *Game) CreateRestoreHealthCommand() EventHandler {
	return func(arg string) {
		ev, err := g.parser.ParseHealthEvent(arg)
		if err != nil {
			return
		}
		g.HandleRestoreHealth(ev)
	}
}

func (g *Game) HandleRestoreHealth(ev HealEvent) {
	user := g.GetOrCreate(ev.PlayerID)
	if stopper, ok := user.state.(RestoreHealthHandler); ok {
		user.state = stopper.HandleRestoreHealth(ev)
	}
}

func (g *Game) CreateDamageCommand() EventHandler {
	return func(arg string) {
		ev, err := g.parser.ParseDmgEvent(arg)
		if err != nil {
			return
		}
		g.HandleDamage(ev)
	}
}

func (g *Game) HandleDamage(ev DamageEvent) {
	user := g.GetOrCreate(ev.PlayerID)
	if damager, ok := user.state.(DamageHandler); ok {
		user.state = damager.HandleDamage(ev)
	}
}

func (g *Game) CreateNextFloorCommand() EventHandler {
	return func(arg string) {
		ev, err := g.parser.ParseEvent(arg)
		if err != nil {
			return
		}
		g.HandleNextFloor(ev)
	}
}

func (g *Game) HandleNextFloor(ev Event) {
	user := g.GetOrCreate(ev.PlayerID)
	if transitioner, ok := user.state.(NextFloorHandler); ok {
		user.state = transitioner.HandleNextFloorCommand(ev)
	}
}

func (g *Game) CreatePrevFloorCommand() EventHandler {
	return func(arg string) {
		ev, err := g.parser.ParseEvent(arg)
		if err != nil {
			return
		}
		g.HandlePrevFloor(ev)
	}
}

func (g *Game) HandlePrevFloor(ev Event) {
	user := g.GetOrCreate(ev.PlayerID)
	if transitioner, ok := user.state.(PrevFloorHandler); ok {
		user.state = transitioner.HandlePrevFloorCommand(ev)
	}
}

func (g *Game) CreateBossFloorCommand() EventHandler {
	return func(arg string) {
		ev, err := g.parser.ParseEvent(arg)
		if err != nil {
			return
		}
		g.HandleBossFloor(ev)
	}
}

func (g *Game) HandleBossFloor(ev Event) {
	user := g.GetOrCreate(ev.PlayerID)
	if transitioner, ok := user.state.(EnterBossFloorHandler); ok {
		user.state = transitioner.HandleBossFloorCommand(ev)
	}
}

func printImpossibleMove(ev *Event) {
	fmt.Printf("[%s] Player [%d] makes an impossible move [%d]\n", ev.Timestamp.Format(timeFormat), ev.PlayerID, ev.ID)
}

// Final report of the game state. Returns info about each user in an unspecified order
func (g *Game) LogFinalReport() {
	for _, user := range g.currentUsers {
		var stateName string
		switch user.state.(type) {
		case *DisqualifiedState:
			stateName = "DISQUAL"
		case *SuccessState:
			stateName = "SUCCESS"
		case *FailState:
			stateName = "FAIL"
		case *LeftState:
			stateName = "SUCCESS"
			for _, floor := range user.floors {
				if floor.monsters > 0 {
					stateName = "FAIL"
				}
			}
		// If user didn't reach the end state we automatically consider him as the failed one, since time ran out
		default:
			stateName = "FAIL"
		}

		avgTime := time.Duration(0)
		clearedFloors := 0

		//Accounting -1 for a boss floor
		for _, floor := range user.floors[:len(user.floors)-1] {
			if !floor.clearedAt.Equal(time.Time{}) {
				avgTime += floor.clearedAt.Sub(floor.enteredAt)
				clearedFloors++
			}
		}
		avgTime /= max(time.Duration(clearedFloors), 1)

		bossFloorDuration := user.floors[len(user.floors)-1].clearedAt.Sub(user.floors[len(user.floors)-1].enteredAt)
		fmt.Printf("[%s] %d [%s %s %s] HP:%d\n", stateName, user.id,
			formatDuration(user.leftDungeon.Sub(user.enteredDungeon)),
			formatDuration(avgTime),
			formatDuration(bossFloorDuration),
			user.health)
	}
}

func (g *Game) GetOrCreate(userID UserID) *User {
	user, ok := g.currentUsers[userID]
	if !ok {
		user = NewUser(userID, g.state.floors, g.state.monsters, g.state.start.Add(g.state.duration))
		g.currentUsers[userID] = user
	}
	return user
}

func formatDuration(d time.Duration) string {
	return time.Unix(0, 0).UTC().Add(d).Format(timeFormat)
}
