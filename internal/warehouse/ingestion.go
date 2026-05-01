package warehouse

import "dream11-inference/internal/events"

type Ingestion struct {
	done chan struct{}
}

func NewIngestion(bus *events.Bus, store *Store) *Ingestion {
	ingestion := &Ingestion{done: make(chan struct{})}
	ch := bus.Subscribe(1024)

	go func() {
		for {
			select {
			case event := <-ch:
				store.Append(event)
			case <-ingestion.done:
				return
			}
		}
	}()

	return ingestion
}

func (i *Ingestion) Stop() {
	close(i.done)
}
