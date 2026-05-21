package solver

import (
	"encoding/json"
	"time"
)

type TimeOnly time.Time

func (do *TimeOnly) UnmarshalJSON(arr []byte) error {
	var s string
	if err := json.Unmarshal(arr, &s); err != nil {
		return err
	}
	parsedTime, err := time.Parse(time.TimeOnly, s)
	if err != nil {
		return err
	}
	*do = TimeOnly(parsedTime)
	return nil
}

type DungeonConfig struct {
	Floors   int           `json:"Floors"`
	Monsters int           `json:"Monsters"`
	OpenAt   TimeOnly      `json:"OpenAt"`
	Duration time.Duration `json:"Duration"`
}
