package jobs_test

import (
	"context"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/jobs"
	dbtest "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

func TestPGLocker_ExclusiveAndReleasable(t *testing.T) {
	db := dbtest.OpenTest(t)
	ctx := context.Background()
	l := jobs.NewPGLocker(db)
	const key int64 = 987654321012345

	rel1, ok, err := l.TryLock(ctx, key)
	if err != nil || !ok {
		t.Fatalf("first lock: ok=%v err=%v", ok, err)
	}
	// A second attempt uses another pooled connection, so it must not get the lock.
	_, ok2, err := l.TryLock(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	if ok2 {
		t.Fatal("lock acquired twice")
	}
	rel1()

	rel3, ok3, err := l.TryLock(ctx, key)
	if err != nil || !ok3 {
		t.Fatalf("lock after release: ok=%v err=%v", ok3, err)
	}
	rel3()
}
