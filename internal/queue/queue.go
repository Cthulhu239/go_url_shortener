package queue

type ClickEvent struct {
	ShortURL string
}

type Queue struct {
	events chan ClickEvent
}

func NewQueue(size int) *Queue {
	return &Queue{
		events: make(chan ClickEvent, size),
	}
}

func (q *Queue) Publish(event ClickEvent) {
	q.events <- event
}

func (q *Queue) Consume() ClickEvent {
	return <-q.events
}

func (q *Queue) Events() <-chan ClickEvent {
    return q.events
}
