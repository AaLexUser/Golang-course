package service

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"
	"hw5/internal/domain"
)

func TestInMemoryUserService_CRUD(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	svc := NewInMemoryUserService()

	users, err := svc.Get(ctx)
	require.NoError(t, err)
	require.NotNil(t, users)
	require.Empty(t, users)

	id1 := uuid.NewV7().String()
	created, err := svc.Create(ctx, id1, domain.CreateUser{Name: "Alice", Age: 30})
	require.NoError(t, err)
	require.Equal(t, domain.User{ID: id1, Name: "Alice", Age: 30}, created)

	autoCreated, err := svc.Create(ctx, "", domain.CreateUser{Name: "Bob", Age: 25})
	require.NoError(t, err)
	parsedID, err := uuid.Parse(autoCreated.ID)
	require.NoError(t, err)
	require.Equal(t, byte(7), parsedID[6]>>4)
	require.Equal(t, "Bob", autoCreated.Name)
	require.Equal(t, 25, autoCreated.Age)

	got, err := svc.GetById(ctx, id1)
	require.NoError(t, err)
	require.Equal(t, created, got)

	_, err = svc.GetById(ctx, "missing-id")
	require.ErrorIs(t, err, domain.ErrUserNotFound)

	users, err = svc.Get(ctx)
	require.NoError(t, err)
	require.Len(t, users, 2)
	require.Contains(t, users, created)
	require.Contains(t, users, autoCreated)

	err = svc.Update(ctx, id1, domain.User{Name: "Alice Updated", Age: 31})
	require.NoError(t, err)

	got, err = svc.GetById(ctx, id1)
	require.NoError(t, err)
	require.Equal(t, domain.User{ID: id1, Name: "Alice Updated", Age: 31}, got)

	err = svc.Update(ctx, "missing-id", domain.User{Name: "Ghost", Age: 99})
	require.ErrorIs(t, err, domain.ErrUserNotFound)

	err = svc.Delete(ctx, id1)
	require.NoError(t, err)

	_, err = svc.GetById(ctx, id1)
	require.ErrorIs(t, err, domain.ErrUserNotFound)

	err = svc.Delete(ctx, id1)
	require.ErrorIs(t, err, domain.ErrUserNotFound)
}

func TestInMemoryUserService_ConcurrentAccess(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	svc := NewInMemoryUserService()

	const workers = 20
	var wg sync.WaitGroup
	wg.Add(workers)

	for i := range workers {
		go func(n int) {
			defer wg.Done()

			id := fmt.Sprintf("user-%02d", n)
			_, err := svc.Create(ctx, id, domain.CreateUser{Name: fmt.Sprintf("User %d", n), Age: 20 + n})
			require.NoError(t, err)

			_, err = svc.GetById(ctx, id)
			require.NoError(t, err)

			_, err = svc.Get(ctx)
			require.NoError(t, err)

			err = svc.Update(ctx, id, domain.User{Name: fmt.Sprintf("Updated %d", n), Age: 30 + n})
			require.NoError(t, err)

			err = svc.Delete(ctx, id)
			require.NoError(t, err)
		}(i)
	}

	wg.Wait()

	users, err := svc.Get(ctx)
	require.NoError(t, err)
	require.Empty(t, users)
}
