package identity_service

import "time"

const emailAttempt = 5

type trial struct {
	total        int
	timeToExpire time.Time
}

type AttemptCounter struct {
	count map[string]trial
}

func NewAttemptCounter() *AttemptCounter {
	return &AttemptCounter{
		count: make(map[string]trial),
	}
}

func (a *AttemptCounter) Attempt(email string) time.Duration {
	var trial trial
	trial = a.count[email]

	if trial.total < emailAttempt {
		trial.total++
		return 0
	} else if trial.total == emailAttempt {
		// trial.timeToExpire = time.Now().Add()
	}
	return time.Until(trial.timeToExpire)
}
