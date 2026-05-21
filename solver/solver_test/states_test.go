package commands_test

import (
	"impulse/solver"
	"impulse/solver/commands"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func TestCombatHandlers(t *testing.T) {
	var startTime, _ = time.Parse(time.TimeOnly, "14:00:00")
	var openTime, _ = time.Parse(time.TimeOnly, "14:05:00")

	state := commands.NewGameState(&solver.DungeonConfig{OpenAt: solver.TimeOnly(openTime)})
	g := commands.NewGame(state)

	playerID := 1
	g.HandleRegistration(*commands.NewEvent(*state, commands.RegisterEventID, startTime, playerID))
	g.HandleEnterDungeon(*commands.NewEvent(*state, commands.EnterDungeonEventID, openTime, playerID))
	user := g.GetOrCreate(playerID)

	t.Run("HandleDamage - Standard and Lethal", func(t *testing.T) {
		g.HandleDamage(commands.DamageEvent{
			Event: commands.Event{PlayerID: playerID, Timestamp: startTime},
			Dmg:   40,
		})
		if user.Health() != 60 {
			t.Errorf("Expected 60 HP, got %d", user.Health())
		}

		g.HandleDamage(commands.DamageEvent{
			Event: commands.Event{PlayerID: playerID, Timestamp: startTime},
			Dmg:   100,
		})
		if user.Health() != 0 {
			t.Errorf("Expected 0 HP after lethal damage, got %d", user.Health())
		}

		if _, ok := user.State().(*commands.FailState); !ok {
			t.Error("User should be in FailState after death")
		}
	})

	t.Run("HandleRestoreHealth - Rule 7 Cap", func(t *testing.T) {
		playerID2 := 2
		g.HandleRegistration(commands.Event{PlayerID: playerID2, Timestamp: time.Now()})
		g.HandleEnterDungeon(commands.Event{PlayerID: playerID2, Timestamp: time.Now()})
		user2 := g.GetOrCreate(playerID2)

		g.HandleDamage(commands.DamageEvent{Event: commands.Event{PlayerID: playerID2}, Dmg: 50})
		g.HandleRestoreHealth(commands.HealEvent{
			Event: commands.Event{PlayerID: playerID2, Timestamp: time.Now()},
			Regen: 500,
		})

		if user2.Health() != 100 {
			t.Errorf("Rule 7 violation: Health capped at %d, want 100", user2.Health())
		}
	})
}

func TestDungeonProgressionHandlers(t *testing.T) {
	g := commands.NewGame(commands.NewGameState(&solver.DungeonConfig{Floors: 2, Monsters: 1}))
	playerID := 10
	g.HandleRegistration(commands.Event{PlayerID: playerID})
	g.HandleEnterDungeon(commands.Event{PlayerID: playerID})
	user := g.GetOrCreate(playerID)

	t.Run("Monster and Boss Kill Logic", func(t *testing.T) {

		g.HandleMonsterKill(commands.Event{PlayerID: playerID, Timestamp: time.Now()})

		g.HandleBossFloor(commands.Event{PlayerID: playerID, Timestamp: time.Now()})

		if user.CurFloor() != len(user.Floors())-1 {
			t.Errorf("Expected to be on boss floor, at index %d", user.CurFloor())
		}

		g.HandleBossKill(commands.Event{PlayerID: playerID, Timestamp: time.Now()})

		if _, ok := user.State().(*commands.SuccessState); !ok {
			t.Errorf("Dungeon should be SUCCESS after boss kill. Current state: %T", user.State())
		}
	})
}

func TestClearAllFloorsRequirement(t *testing.T) {
	g := commands.NewGame(commands.NewGameState(&solver.DungeonConfig{Floors: 2, Monsters: 2}))
	playerID := 20
	g.HandleRegistration(commands.Event{PlayerID: playerID})
	g.HandleEnterDungeon(commands.Event{PlayerID: playerID})
	g.HandleMonsterKill(commands.Event{PlayerID: playerID})
	g.HandleBossFloor(commands.Event{PlayerID: playerID})
	g.HandleBossKill(commands.Event{PlayerID: playerID})
	user := g.GetOrCreate(playerID)
	if _, ok := user.State().(*commands.SuccessState); ok {
		t.Error("Dungeon should not be SUCCESS if previous floors are uncleared")
	}
}

func TestImpossibleMovePrevention(t *testing.T) {
	g := commands.NewGame(commands.NewGameState(&solver.DungeonConfig{}))
	playerID := 10
	g.HandleRegistration(commands.Event{PlayerID: playerID})
	g.HandleEnterDungeon(commands.Event{PlayerID: playerID})

	output := getStdoutString(func() {
		g.HandleBossKill(commands.Event{ID: commands.BossKillEventID, PlayerID: playerID, Timestamp: time.Now()})
	})

	if !strings.Contains(output, "makes an impossible move [7]") {
		t.Errorf("Expected impossible move log for early boss kill, got: %s", output)
	}

	user := g.GetOrCreate(playerID)
	if _, ok := user.State().(*commands.SuccessState); ok {
		t.Error("User should NOT be in SuccessState after an impossible boss kill")
	}
}

func TestTerminalStatePersistence(t *testing.T) {
	g := commands.NewGame(commands.NewGameState(&solver.DungeonConfig{}))
	playerID := 77

	g.HandleRegistration(commands.Event{PlayerID: playerID})
	g.HandleEnterDungeon(commands.Event{PlayerID: playerID})
	g.HandleDamage(commands.DamageEvent{
		Event: commands.Event{PlayerID: playerID},
		Dmg:   100,
	})

	user := g.GetOrCreate(playerID)
	if _, ok := user.State().(*commands.FailState); !ok {
		t.Fatal("Setup failed: Player should be in FailState")
	}

	t.Run("Dead cannot heal", func(t *testing.T) {
		g.HandleRestoreHealth(commands.HealEvent{
			Event: commands.Event{ID: commands.RestoreHealthEventID, PlayerID: playerID},
			Regen: 50,
		})

		if user.Health() != 0 {
			t.Errorf("Dead players should not be able to heal. Health: %d, expected 0", user.Health())
		}
	})

	t.Run("Dead cannot kill monsters", func(t *testing.T) {
		output := getStdoutString(func() {
			g.HandleMonsterKill(commands.Event{ID: commands.MonsterKillEventID, PlayerID: playerID})
		})

		if !strings.Contains(output, "makes an impossible move") {
			t.Errorf("Expected impossible move log when dead player tries to kill monsters, got \"%s\"", output)
		}
	})
}

func TestFloorEntryTimestamps(t *testing.T) {
	g := commands.NewGame(commands.NewGameState(&solver.DungeonConfig{Floors: 2}))
	playerID := 9
	firstEntry := time.Now()
	secondEntry := firstEntry.Add(time.Minute)

	g.HandleRegistration(commands.Event{PlayerID: playerID})
	g.HandleEnterDungeon(commands.Event{PlayerID: playerID, Timestamp: firstEntry})

	user := g.GetOrCreate(playerID)

	g.HandleNextFloor(commands.Event{PlayerID: playerID, Timestamp: secondEntry})
	g.HandlePrevFloor(commands.Event{PlayerID: playerID, Timestamp: secondEntry.Add(time.Minute)})

	initialFloor := user.Floors()[0]
	if !initialFloor.EnteredAt().Equal(firstEntry) {
		t.Errorf("Floor entry time was overwritten, expected %v, got %v", firstEntry, initialFloor.EnteredAt())
	}
}

func getStdoutString(command func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	command()
	w.Close()
	os.Stdout = old
	result, _ := io.ReadAll(r)
	return string(result)
}
