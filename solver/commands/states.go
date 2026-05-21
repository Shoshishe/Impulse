package commands

import (
	"fmt"
	"time"
)

// Represents the state of floors for particular user
type Floor struct {
	//Count of currently active mobs
	monsters  int
	enteredAt time.Time
	clearedAt time.Time
}

func (f *Floor) Monsters() int        { return f.monsters }
func (f *Floor) EnteredAt() time.Time { return f.enteredAt }
func (f *Floor) ClearedAt() time.Time { return f.clearedAt }

type User struct {
	id             UserID
	health         int
	floors         []Floor
	curFloor       int
	enteredDungeon time.Time
	//Represents the time when user left dungeon, or simply the closing time, if the user didn't manage to complete in time
	leftDungeon time.Time
	state       UserState
}

// Public getters for observability during testing. No need for having setters for other packages
// If someone want to work with user, he would do it through methods of state field
func (u *User) Id() UserID                { return u.id }
func (u *User) Health() int               { return u.health }
func (u *User) Floors() []Floor           { return u.floors }
func (u *User) CurFloor() int             { return u.curFloor }
func (u *User) EnteredDungeon() time.Time { return u.enteredDungeon }
func (u *User) LeftDungeon() time.Time    { return u.leftDungeon }
func (u *User) State() UserState          { return u.state }

type UserID = int

// Returns new user with given amount of floors and monster in each of them (except of the last, the boss floor).
func NewUser(id, floors, monsters int, closing time.Time) *User {
	usr := &User{id: id, floors: make([]Floor, floors), health: 100, leftDungeon: closing}
	// Last floor is the boss floor, so we account for that
	for i := range floors - 1 {
		usr.floors[i].monsters = monsters
	}
	if len(usr.floors) > 0 {
		usr.floors[floors-1].monsters = 1
	}
	usr.state = NewInitialState(usr)
	return usr
}

type InitialState struct {
	user *User
}

func NewInitialState(user *User) *InitialState { return &InitialState{user: user} }
func (state *InitialState) Owner() *User       { return state.user }
func (state *InitialState) transitionToDisqualified(event *Event) *DisqualifiedState {
	fmt.Printf("[%s] Player [%d] is disqualified\n", event.Timestamp.Format(timeFormat), state.user.id)
	state.user.enteredDungeon = event.Timestamp
	state.user.leftDungeon = event.Timestamp
	return NewDisqualifiedState(state.user)
}
func (state *InitialState) HandleRegistrationCommand(event Event) UserState {
	if event.state.start.Before(event.Timestamp) {
		return state.transitionToDisqualified(&event)
	}
	fmt.Printf("[%s] Player [%d] registered\n", event.Timestamp.Format(timeFormat), state.user.id)
	return NewRegisteredState(state.user)
}

// Every other state command results in user being disqualified, since
// the user didn't complete registration in this state

func (state *InitialState) HandleBossFloorCommand(event Event) UserState {
	return state.transitionToDisqualified(&event)
}
func (state *InitialState) HandleBossKillCommand(event Event) UserState {
	return state.transitionToDisqualified(&event)
}
func (state *InitialState) HandleDamage(event DamageEvent) UserState {
	return state.transitionToDisqualified(&event.Event)
}
func (state *InitialState) HandleEnterDungeon(event Event) UserState {
	return state.transitionToDisqualified(&event)
}
func (state *InitialState) HandleNextFloorCommand(event Event) UserState {
	return state.transitionToDisqualified(&event)
}
func (state *InitialState) HandlePrevFloorCommand(event Event) UserState {
	return state.transitionToDisqualified(&event)
}
func (state *InitialState) HandleMonsterKill(event Event) UserState {
	return state.transitionToDisqualified(&event)
}
func (state *InitialState) HandleNoContinue(event Event) UserState {
	return state.transitionToDisqualified(&event)
}
func (state *InitialState) HandleRestoreHealth(event HealEvent) UserState {
	return state.transitionToDisqualified(&event.Event)
}
func (state *InitialState) HandleLeaveCommand(event Event) UserState {
	return state.transitionToDisqualified(&event)
}

type RegisteredState struct{ user *User }

func NewRegisteredState(user *User) *RegisteredState { return &RegisteredState{user: user} }
func (state *RegisteredState) Owner() *User          { return state.user }
func (state *RegisteredState) HandleEnterDungeon(event Event) UserState {
	if event.state.start.After(event.Timestamp) {
		printImpossibleMove(&event)
		return state
	}
	state.user.enteredDungeon = event.Timestamp
	if len(state.user.floors) > 0 {
		state.user.floors[0].enteredAt = event.Timestamp
	}
	fmt.Printf("[%s] Player [%d] entered the dungeon\n", event.Timestamp.Format(timeFormat), state.user.id)
	return NewPlayingState(state.user)
}

type PlayingState struct {
	user *User
}

func (state *PlayingState) Owner() *User { return state.user }
func NewPlayingState(user *User) *PlayingState {
	return &PlayingState{user: user}
}

func (state *PlayingState) HandleNextFloorCommand(event Event) UserState {
	if state.user.curFloor == len(state.user.floors) {
		printImpossibleMove(&event)
		return state
	}
	state.user.curFloor++
	if state.user.floors[state.user.curFloor].enteredAt.Equal(time.Time{}) {
		state.user.floors[state.user.curFloor].enteredAt = event.Timestamp
	}

	fmt.Printf("[%s] Player [%d] went to the next floor\n", event.Timestamp.Format(timeFormat), event.PlayerID)
	if state.user.curFloor == len(state.user.floors) {
		fmt.Printf("[%s] Player [%d] entered the boss's floor\n", event.Timestamp.Format(timeFormat), event.PlayerID)
		return NewBossFloorState(state.user)
	}
	return state
}

func (state *PlayingState) HandlePrevFloorCommand(event Event) UserState {
	if state.user.curFloor == 0 {
		printImpossibleMove(&event)
		return state
	}
	state.user.curFloor--
	if state.user.floors[state.user.curFloor].enteredAt.Equal(time.Time{}) {
		state.user.floors[state.user.curFloor].enteredAt = event.Timestamp
	}
	fmt.Printf("[%s] Player [%d] went to the previous floor\n", event.Timestamp.Format(timeFormat), event.PlayerID)
	return state
}

func (state *PlayingState) HandleBossFloorCommand(event Event) UserState {
	state.user.curFloor = len(state.user.floors) - 1
	fmt.Printf("[%s] Player [%d] entered the boss's floor\n", event.Timestamp.Format(timeFormat), event.PlayerID)
	if state.user.floors[state.user.curFloor].enteredAt.Equal(time.Time{}) {
		state.user.floors[state.user.curFloor].enteredAt = event.Timestamp
	}
	return NewBossFloorState(state.user)
}

func (state *PlayingState) HandleDamage(event DamageEvent) UserState {
	if event.Dmg <= 0 {
		return state
	}
	dmg := min(event.Dmg, state.user.health)
	fmt.Printf("[%s] Player [%d] received [%d] of damage\n", event.Timestamp.Format(timeFormat), event.PlayerID, dmg)
	state.user.health -= dmg
	if state.user.health == 0 {
		fmt.Printf("[%s] Player [%d] is dead\n", event.Timestamp.Format(timeFormat), event.PlayerID)
		state.user.leftDungeon = event.Timestamp
		return NewFailState(state.user)
	}
	return state
}

func (state *PlayingState) HandleRestoreHealth(event HealEvent) UserState {
	if event.Regen <= 0 {
		return state
	}
	regen := min(100-state.user.health, event.Regen)
	fmt.Printf("[%s] Player [%d] has restored [%d] of health\n", event.Timestamp.Format(timeFormat), event.PlayerID, regen)
	return state
}

func (state *PlayingState) HandleLeaveCommand(event Event) UserState {
	state.user.leftDungeon = event.Timestamp
	fmt.Printf("[%s] Player [%d] left the dungeon\n", event.Timestamp.Format(timeFormat), event.ID)
	return NewFailState(state.user)
}

func (state *PlayingState) HandleMonsterKill(event Event) UserState {
	if state.user.floors[state.user.curFloor].monsters == 0 {
		printImpossibleMove(&event)
		return state
	}
	fmt.Printf("[%s] Player [%d] killed the monster\n", event.Timestamp.Format(timeFormat), event.PlayerID)
	state.user.floors[state.user.curFloor].monsters--
	if state.user.floors[state.user.curFloor].monsters == 0 {
		state.user.floors[state.user.curFloor].clearedAt = event.Timestamp
	}
	for _, floor := range state.user.floors {
		if floor.monsters != 0 {
			return state
		}
	}
	return NewSuccessState(state.user)
}

type BossFloorState struct {
	user *User
}

func (state *BossFloorState) Owner() *User         { return state.user }
func NewBossFloorState(user *User) *BossFloorState { return &BossFloorState{user: user} }

func (state *BossFloorState) HandleBossKillCommand(ev Event) UserState {
	if state.user.floors[len(state.user.floors)-1].monsters == 0 {
		printImpossibleMove(&ev)
	}
	fmt.Printf("[%s] Player [%d] killed the boss\n", ev.Timestamp.Format(timeFormat), ev.PlayerID)
	state.user.floors[len(state.user.floors)-1].monsters--
	state.user.floors[state.user.curFloor].clearedAt = ev.Timestamp
	for _, floor := range state.user.floors {
		if floor.monsters != 0 {
			return state
		}
	}
	return NewSuccessState(state.user)
}

func (state *BossFloorState) HandleDamage(event DamageEvent) UserState {
	if event.Dmg <= 0 {
		return state
	}
	dmg := min(event.Dmg, state.user.health)
	fmt.Printf("[%s] Player [%d] received [%d] of damage\n", event.Timestamp.Format(timeFormat), event.PlayerID, dmg)
	state.user.health -= dmg
	if state.user.health == 0 {
		fmt.Printf("[%s] Player [%d] is dead\n", event.Timestamp.Format(timeFormat), event.PlayerID)
		return NewFailState(state.user)
	}
	return state
}

func (state *BossFloorState) HandleRestoreHealth(event HealEvent) UserState {
	if event.Regen <= 0 {
		return state
	}
	state.user.health = min(100, state.user.health+event.Regen)
	fmt.Printf("[%s] Player [%d] has restored [%d] of health\n", event.Timestamp.Format(timeFormat), event.PlayerID, event.Regen)
	return state
}

func (state *BossFloorState) HandleLeaveCommand(event Event) UserState {
	fmt.Printf("[%s] Player [%d] left the dungeon\n", event.Timestamp.Format(timeFormat), event.PlayerID)
	return NewLeftState(state.user)
}

func (state *BossFloorState) HandleNoContinue(event NoContinueEvent) UserState {
	fmt.Printf("[%s] Player [%d] cannot continue due to %s\n", event.Timestamp.Format(timeFormat), event.PlayerID, event.Reason)
	return NewFailState(state.user)
}

type SuccessState struct{ user *User }

func NewSuccessState(user *User) *SuccessState { return &SuccessState{user: user} }
func (state *SuccessState) Owner() *User       { return state.user }
func (state *SuccessState) HandleLeaveCommand(event Event) UserState {
	fmt.Printf("[%s] Player [%d] left the dungeon\n", event.Timestamp.Format(timeFormat), event.PlayerID)
	state.user.leftDungeon = event.Timestamp
	return NewLeftState(state.user)
}

//Those three states represent the terminal states of state machine - there are no transitions from them

type LeftState struct{ user *User }

func (state *LeftState) Owner() *User    { return state.user }
func NewLeftState(user *User) *LeftState { return &LeftState{user: user} }

type DisqualifiedState struct{ user *User }

func (state *DisqualifiedState) Owner() *User            { return state.user }
func NewDisqualifiedState(user *User) *DisqualifiedState { return &DisqualifiedState{user: user} }

type FailState struct{ user *User }

func NewFailState(user *User) *FailState { return &FailState{user: user} }
func (state *FailState) Owner() *User    { return state.user }
