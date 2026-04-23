package task

import (
	"context"
	"errors"
	"testing"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type stubRepo struct {
	createFn  func(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	getByIDFn func(ctx context.Context, id int64) (*taskdomain.Task, error)
	updateFn  func(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	deleteFn  func(ctx context.Context, id int64) error
	listFn    func(ctx context.Context, filter ListFilter) ([]taskdomain.Task, error)
}

func (s *stubRepo) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	return s.createFn(ctx, task)
}

func (s *stubRepo) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if s.getByIDFn == nil {
		return nil, nil
	}
	return s.getByIDFn(ctx, id)
}

func (s *stubRepo) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	return s.updateFn(ctx, task)
}

func (s *stubRepo) Delete(ctx context.Context, id int64) error {
	return s.deleteFn(ctx, id)
}

func (s *stubRepo) List(ctx context.Context, filter ListFilter) ([]taskdomain.Task, error) {
	if s.listFn == nil {
		return []taskdomain.Task{}, nil
	}
	return s.listFn(ctx, filter)
}

func TestServiceCreateDefaultsStatusAndTimestamps(t *testing.T) {
	fixedNow := time.Date(2026, 4, 23, 12, 0, 0, 0, time.UTC)
	repo := &stubRepo{
		createFn: func(_ context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
			if task.Title != "Title" {
				t.Fatalf("unexpected title: %q", task.Title)
			}
			if task.Description != "Desc" {
				t.Fatalf("unexpected description: %q", task.Description)
			}
			if task.Status != taskdomain.StatusNew {
				t.Fatalf("unexpected status: %q", task.Status)
			}
			if !task.CreatedAt.Equal(fixedNow) {
				t.Fatalf("unexpected created_at: %s", task.CreatedAt)
			}
			if !task.UpdatedAt.Equal(fixedNow) {
				t.Fatalf("unexpected updated_at: %s", task.UpdatedAt)
			}

			created := *task
			created.ID = 1
			return &created, nil
		},
	}

	service := NewService(repo)
	service.now = func() time.Time { return fixedNow }

	created, err := service.Create(context.Background(), CreateInput{
		Title:       "  Title  ",
		Description: " Desc ",
	})
	if err != nil {
		t.Fatalf("create returned error: %v", err)
	}
	if created.ID != 1 {
		t.Fatalf("unexpected created id: %d", created.ID)
	}
}

func TestServiceCreateRejectsInvalidInput(t *testing.T) {
	repo := &stubRepo{
		createFn: func(_ context.Context, _ *taskdomain.Task) (*taskdomain.Task, error) {
			t.Fatal("repo.Create must not be called for invalid input")
			return nil, nil
		},
	}

	service := NewService(repo)

	_, err := service.Create(context.Background(), CreateInput{
		Title:  "  ",
		Status: taskdomain.StatusNew,
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got: %v", err)
	}
}

func TestServiceUpdateValidatesIDAndStatus(t *testing.T) {
	repo := &stubRepo{
		updateFn: func(_ context.Context, _ *taskdomain.Task) (*taskdomain.Task, error) {
			t.Fatal("repo.Update must not be called for invalid input")
			return nil, nil
		},
	}

	service := NewService(repo)

	_, err := service.Update(context.Background(), 0, UpdateInput{
		Title:  "Task",
		Status: taskdomain.StatusNew,
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for invalid id, got: %v", err)
	}

	_, err = service.Update(context.Background(), 1, UpdateInput{
		Title:  "Task",
		Status: "bad_status",
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for invalid status, got: %v", err)
	}
}

func TestServiceDeleteValidatesID(t *testing.T) {
	repo := &stubRepo{
		deleteFn: func(_ context.Context, _ int64) error {
			t.Fatal("repo.Delete must not be called for invalid id")
			return nil
		},
	}

	service := NewService(repo)
	err := service.Delete(context.Background(), -1)
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got: %v", err)
	}
}

func TestServiceListValidatesAndPassesFilter(t *testing.T) {
	repo := &stubRepo{
		listFn: func(_ context.Context, filter ListFilter) ([]taskdomain.Task, error) {
			if filter.Status != taskdomain.StatusDone {
				t.Fatalf("unexpected status filter: %q", filter.Status)
			}
			return []taskdomain.Task{}, nil
		},
	}

	service := NewService(repo)

	_, err := service.List(context.Background(), ListInput{
		Status: taskdomain.StatusDone,
	})
	if err != nil {
		t.Fatalf("list returned error: %v", err)
	}

	_, err = service.List(context.Background(), ListInput{
		Status: "invalid",
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got: %v", err)
	}
}
