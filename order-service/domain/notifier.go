package domain

import "sync"

type StatusUpdate struct {
	OrderID int64
	Status  string
}

type OrderNotifier struct {
	mu   sync.RWMutex
	subs map[int64][]chan StatusUpdate
}

func NewOrderNotifier() *OrderNotifier {
	return &OrderNotifier{
		subs: make(map[int64][]chan StatusUpdate),
	}
}

func (n *OrderNotifier) Subscribe(orderID int64) chan StatusUpdate {
	n.mu.Lock()
	defer n.mu.Unlock()
	ch := make(chan StatusUpdate, 16)
	n.subs[orderID] = append(n.subs[orderID], ch)
	return ch
}

func (n *OrderNotifier) Unsubscribe(orderID int64, ch chan StatusUpdate) {
	n.mu.Lock()
	defer n.mu.Unlock()
	subs := n.subs[orderID]
	for i, sub := range subs {
		if sub == ch {
			n.subs[orderID] = append(subs[:i], subs[i+1:]...)
			close(ch)
			break
		}
	}
	if len(n.subs[orderID]) == 0 {
		delete(n.subs, orderID)
	}
}

func (n *OrderNotifier) Publish(orderID int64, status string) {
	n.mu.RLock()
	defer n.mu.RUnlock()
	for _, ch := range n.subs[orderID] {
		select {
		case ch <- StatusUpdate{OrderID: orderID, Status: status}:
		default:
		}
	}
}
