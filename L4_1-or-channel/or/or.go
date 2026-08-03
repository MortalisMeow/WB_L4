package or

import (
	"sync"
)

func Or(channels ...<-chan interface{}) <-chan interface{} {
	switch len(channels) {
	case 0:
		closed := make(chan interface{})
		close(closed)
		return closed
	case 1:
		return channels[0]
	}

	orDone := make(chan interface{})
	var once sync.Once

	for _, ch := range channels {
		go func(ch <-chan interface{}) {
			select {
			case <-ch:
				once.Do(func() {
					close(orDone)
				})
			case <-orDone:
			}
		}(ch)
	}

	return orDone
}
