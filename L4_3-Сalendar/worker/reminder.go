package worker

import (
	"calendar/logger"
	"calendar/models"
	"time"
)

type ReminderTask struct {
	Event *models.Event
}

type Reminder struct {
	ch     chan ReminderTask
	logger *logger.Logger
}

func NewReminder(log *logger.Logger) *Reminder {
	r := &Reminder{
		ch:     make(chan ReminderTask, 100),
		logger: log,
	}
	go r.run()
	return r
}

func (r *Reminder) Add(event *models.Event) {
	r.ch <- ReminderTask{Event: event}
}

func (r *Reminder) run() {
	for task := range r.ch {
		go r.waitAndRemind(task)
	}
}

func (r *Reminder) waitAndRemind(task ReminderTask) {
	event := task.Event
	now := time.Now()

	if event.RemindAt.After(now) {
		duration := event.RemindAt.Sub(now)
		time.Sleep(duration)
	}

	r.logger.Info("REMINDER: event '%s' at %s", event.Title, event.StartTime.Format(time.RFC3339))
}

func (r *Reminder) Stop() {
	close(r.ch)
}
