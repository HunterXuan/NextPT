package economy

import (
	"testing"
	"time"

	"server/internal/model/entity"
)

func TestComputeProgress(t *testing.T) {
	uc := NewEconomyCheckinUsecase()
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.Local)

	t.Run("not checked in with active streak", func(t *testing.T) {
		logs := []entity.EconomyBonusLog{
			{Period: "2026-12-11", Amount: 14},
			{Period: "2026-12-10", Amount: 12},
			{Period: "2026-12-09", Amount: 10},
			{Period: "2026-12-07", Amount: 10},
		}
		checkedIn, streak, todayReward := uc.computeProgress(now, logs)
		if checkedIn || streak != 3 || todayReward != 0 {
			t.Fatalf("got (%v, %d, %v), want (false, 3, 0)", checkedIn, streak, todayReward)
		}
	})

	t.Run("checked in today continues streak", func(t *testing.T) {
		logs := []entity.EconomyBonusLog{
			{Period: "2026-12-12", Amount: 16},
			{Period: "2026-12-11", Amount: 14},
			{Period: "2026-12-10", Amount: 12},
		}
		checkedIn, streak, todayReward := uc.computeProgress(now, logs)
		if !checkedIn || streak != 3 || todayReward != 16 {
			t.Fatalf("got (%v, %d, %v), want (true, 3, 16)", checkedIn, streak, todayReward)
		}
	})

	t.Run("broken streak resets to zero", func(t *testing.T) {
		logs := []entity.EconomyBonusLog{{Period: "2026-12-10", Amount: 12}}
		checkedIn, streak, _ := uc.computeProgress(now, logs)
		if checkedIn || streak != 0 {
			t.Fatalf("got (%v, %d), want (false, 0)", checkedIn, streak)
		}
	})
}

func TestRollReward(t *testing.T) {
	uc := NewEconomyCheckinUsecase()
	cfg := dailyCheckinConfig{
		Enabled:       true,
		BaseBonus:     10,
		LuckStep:      2,
		MaxDailyBonus: 30,
	}

	if got := uc.rollReward(5, cfg, func() float64 { return 0 }); got != 10 {
		t.Fatalf("min roll: got %v, want 10", got)
	}
	if got := uc.rollReward(5, cfg, func() float64 { return 0.9999 }); got != 20 {
		t.Fatalf("max roll day 5: got %v, want 20", got)
	}
	if got := uc.rollReward(99, cfg, func() float64 { return 0.9999 }); got != 30 {
		t.Fatalf("capped roll day 99: got %v, want 30", got)
	}
}

func TestSecondsUntilEndOfDay(t *testing.T) {
	uc := NewEconomyCheckinUsecase()
	if got := uc.secondsUntilEndOfDay(time.Date(2026, 12, 12, 23, 0, 0, 0, time.Local)); got != 3600 {
		t.Fatalf("got %d, want 3600", got)
	}
	if got := uc.secondsUntilEndOfDay(time.Date(2026, 12, 12, 23, 59, 50, 0, time.Local)); got != 60 {
		t.Fatalf("got %d, want 60", got)
	}
}
