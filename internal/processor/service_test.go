package processor

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"TestTask/internal/models"
)

func TestSimpleFlow(t *testing.T) {
	svc := New(2)
	defer svc.Shutdown()

	userID := 10
	amount := 100

	err := svc.Submit(context.Background(), models.Order{
		ID:     1,
		UserID: userID,
		Amount: amount,
	})

	if err != nil {
		t.Fatalf("Failed to submit order: %v", err)
	}

	time.Sleep(300 * time.Millisecond)

	bal := svc.GetBalance(userID)
	if bal != amount {
		t.Errorf("Expected balance %d, got %d", amount, bal)
	}
}

func TestConcurrency(t *testing.T) {
	workers := 50
	svc := New(workers)

	usersCount := 50
	ordersPerUser := 20
	amountPerOrder := 10

	var wg sync.WaitGroup

	for i := 0; i < usersCount; i++ {
		wg.Add(1)
		go func(uid int) {
			defer wg.Done()
			for j := 0; j < ordersPerUser; j++ {
				err := svc.Submit(context.Background(), models.Order{
					ID:     uid*1000 + j,
					UserID: uid,
					Amount: amountPerOrder,
				})
				if err != nil {
					t.Errorf("Failed to submit order for user %d: %v", uid, err)
				}
			}
		}(i)
	}

	wg.Wait()
	fmt.Println("Orders submitted. Waiting for processor to drain...")
	svc.Shutdown()

	expectedBalance := ordersPerUser * amountPerOrder
	for i := 0; i < usersCount; i++ {
		bal := svc.GetBalance(i)
		if bal != expectedBalance {
			t.Errorf("User %d: expected balance %d, got %d. LOST MONEY!", i, expectedBalance, bal)
		}
	}
}

func TestShutdown(t *testing.T) {
	svc := New(2)

	if err := svc.Submit(context.Background(), models.Order{UserID: 1, Amount: 10}); err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	svc.Shutdown()

	err := svc.Submit(context.Background(), models.Order{UserID: 1, Amount: 20})
	if err == nil {
		t.Error("Expected error after shutdown, got nil")
	}

	bal := svc.GetBalance(1)
	if bal != 10 {
		t.Errorf("Expected balance 10 (first order), got %d", bal)
	}
}

func TestSubmitTimeout(t *testing.T) {
	svc := New(1)
	defer svc.Shutdown()

	ctx := context.Background()
	for i := 0; i < 105; i++ {
		_ = svc.Submit(ctx, models.Order{UserID: 1, Amount: 1})
	}

	shortCtx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()

	err := svc.Submit(shortCtx, models.Order{UserID: 1, Amount: 100})

	if err == nil {
		t.Error("Expected timeout error, got nil!")
	} else if err != context.DeadlineExceeded {
		t.Errorf("Expected DeadlineExceeded, got %v", err)
	}
}
