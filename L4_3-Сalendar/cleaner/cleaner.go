package cleaner

import (
	"calendar/logger"
	"calendar/models"
	"time"
)

type Cleaner struct {
	store    *models.Store
	logger   *logger.Logger
	interval time.Duration
	stopCh   chan struct{}
}

func New(store *models.Store, log *logger.Logger, interval time.Duration) *Cleaner {
	c := &Cleaner{
		store:    store,
		logger:   log,
		interval: interval,
		stopCh:   make(chan struct{}),
	}
	go c.run()
	return c
}

func (c *Cleaner) run() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.clean()
		case <-c.stopCh:
			return
		}
	}
}

func (c *Cleaner) clean() {
	before := time.Now().Add(-24 * time.Hour)
	count := c.store.ArchiveOld(before)
	if count > 0 {
		c.logger.Info("archived %d old events", count)
	}
}

func (c *Cleaner) Stop() {
	close(c.stopCh)
}
