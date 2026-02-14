// Package processor implements the concurrent order processing logic.
package processor

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"

	"TestTask/internal/models"
)

// Service handles concurrent order processing ensuring sequential execution per user.
type Service struct {
	workerChans []chan models.Order
	wg          sync.WaitGroup
	balances    map[int]int
	mu          sync.RWMutex
	isShutdown  atomic.Bool
}

// New creates a new Service instance with a specified number of workers.
func New(workersCount int) *Service {
	if workersCount <= 0 {
		panic("workers count must be > 0")
	}

	s := &Service{
		workerChans: make([]chan models.Order, workersCount),
		balances:    make(map[int]int),
	}

	for i := 0; i < workersCount; i++ {
		s.workerChans[i] = make(chan models.Order, 100)
		s.wg.Add(1)
		go s.worker(i)
	}

	return s
}

func (s *Service) worker(id int) {
	defer s.wg.Done()
	for order := range s.workerChans[id] {
		s.process(id, order)
	}
	fmt.Printf("[Worker %d] Stopped\n", id)
}

func (s *Service) process(workerID int, o models.Order) {
	jitter := time.Duration(rand.Intn(150)) * time.Millisecond
	time.Sleep(50*time.Millisecond + jitter)

	s.mu.Lock()
	s.balances[o.UserID] += o.Amount
	newBal := s.balances[o.UserID]
	s.mu.Unlock()

	fmt.Printf("[Worker %d] Order %d processed. User: %d, Balance: %d\n",
		workerID, o.ID, o.UserID, newBal)
}

// Submit sends an order to the processing queue.
// It respects the context cancellation and returns an error if the service is down or context dies.
func (s *Service) Submit(ctx context.Context, o models.Order) error {
	if s.isShutdown.Load() {
		return errors.New("service is shutting down")
	}

	shardID := o.UserID % len(s.workerChans)

	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Recovered from panic during submit: %v\n", r)
		}
	}()

	select {
	case s.workerChans[shardID] <- o:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// GetBalance returns the current balance for a user safely.
func (s *Service) GetBalance(userID int) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.balances[userID]
}

// Shutdown gracefully stops the service, waiting for all pending orders to be processed.
func (s *Service) Shutdown() {
	if !s.isShutdown.CompareAndSwap(false, true) {
		return
	}

	fmt.Println("Shutting down... draining channels.")
	for _, ch := range s.workerChans {
		close(ch)
	}
	s.wg.Wait()
	fmt.Println("All workers finished.")
}
