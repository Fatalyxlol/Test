package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

type usecaseStub struct {
	createFn   func(ctx context.Context, input taskusecase.CreateInput) (*taskdomain.Task, error)
	getByIDFn  func(ctx context.Context, id int64) (*taskdomain.Task, error)
	updateFn   func(ctx context.Context, id int64, input taskusecase.UpdateInput) (*taskdomain.Task, error)
	deleteFn   func(ctx context.Context, id int64) error
	listFn     func(ctx context.Context, input taskusecase.ListInput) ([]taskdomain.Task, error)
	scheduleFn func(ctx context.Context, id int64, input taskusecase.ScheduleInput) ([]string, error)
}

func (u *usecaseStub) Create(ctx context.Context, input taskusecase.CreateInput) (*taskdomain.Task, error) {
	return u.createFn(ctx, input)
}

func (u *usecaseStub) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	return u.getByIDFn(ctx, id)
}

func (u *usecaseStub) Update(ctx context.Context, id int64, input taskusecase.UpdateInput) (*taskdomain.Task, error) {
	return u.updateFn(ctx, id, input)
}

func (u *usecaseStub) Delete(ctx context.Context, id int64) error {
	return u.deleteFn(ctx, id)
}

func (u *usecaseStub) List(ctx context.Context, input taskusecase.ListInput) ([]taskdomain.Task, error) {
	return u.listFn(ctx, input)
}

func (u *usecaseStub) Schedule(ctx context.Context, id int64, input taskusecase.ScheduleInput) ([]string, error) {
	return u.scheduleFn(ctx, id, input)
}

func TestTaskHandlerCreateReturns201(t *testing.T) {
	usecase := &usecaseStub{
		createFn: func(_ context.Context, input taskusecase.CreateInput) (*taskdomain.Task, error) {
			if input.Title != "Task" {
				t.Fatalf("unexpected title: %q", input.Title)
			}
			return &taskdomain.Task{
				ID:          1,
				Title:       input.Title,
				Description: input.Description,
				Status:      taskdomain.StatusNew,
				CreatedAt:   time.Date(2026, 4, 23, 0, 0, 0, 0, time.UTC),
				UpdatedAt:   time.Date(2026, 4, 23, 0, 0, 0, 0, time.UTC),
			}, nil
		},
	}
	handler := NewTaskHandler(usecase)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", strings.NewReader(`{"title":"Task","description":"Desc"}`))
	recorder := httptest.NewRecorder()

	handler.Create(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", recorder.Code)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("unexpected content-type: %q", got)
	}
	if !strings.Contains(recorder.Body.String(), `"id":1`) {
		t.Fatalf("expected id in response body, got: %s", recorder.Body.String())
	}
}

func TestTaskHandlerGetByIDNotFoundReturns404(t *testing.T) {
	usecase := &usecaseStub{
		getByIDFn: func(_ context.Context, _ int64) (*taskdomain.Task, error) {
			return nil, taskdomain.ErrNotFound
		},
	}
	handler := NewTaskHandler(usecase)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks/10", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "10"})
	recorder := httptest.NewRecorder()

	handler.GetByID(recorder, req)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), taskdomain.ErrNotFound.Error()) {
		t.Fatalf("expected not found message, got: %s", recorder.Body.String())
	}
}

func TestTaskHandlerGetByIDInvalidIDReturns400(t *testing.T) {
	usecase := &usecaseStub{
		getByIDFn: func(_ context.Context, _ int64) (*taskdomain.Task, error) {
			t.Fatal("usecase.GetByID must not be called for invalid id")
			return nil, nil
		},
	}
	handler := NewTaskHandler(usecase)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks/invalid", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "invalid"})
	recorder := httptest.NewRecorder()

	handler.GetByID(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "invalid task id") {
		t.Fatalf("expected invalid id message, got: %s", recorder.Body.String())
	}
}

func TestTaskHandlerListReturns200(t *testing.T) {
	usecase := &usecaseStub{
		listFn: func(_ context.Context, input taskusecase.ListInput) ([]taskdomain.Task, error) {
			if input.Status != "" {
				t.Fatalf("expected empty status filter, got: %q", input.Status)
			}
			return []taskdomain.Task{
				{
					ID:          2,
					Title:       "Second",
					Description: "",
					Status:      taskdomain.StatusDone,
					CreatedAt:   time.Date(2026, 4, 23, 0, 0, 0, 0, time.UTC),
					UpdatedAt:   time.Date(2026, 4, 23, 0, 0, 0, 0, time.UTC),
				},
			}, nil
		},
	}
	handler := NewTaskHandler(usecase)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks", nil)
	recorder := httptest.NewRecorder()

	handler.List(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), `"status":"done"`) {
		t.Fatalf("expected task list payload, got: %s", recorder.Body.String())
	}
}

func TestTaskHandlerListPassesStatusFilter(t *testing.T) {
	usecase := &usecaseStub{
		listFn: func(_ context.Context, input taskusecase.ListInput) ([]taskdomain.Task, error) {
			if input.Status != taskdomain.StatusInProgress {
				t.Fatalf("unexpected status filter: %q", input.Status)
			}
			return []taskdomain.Task{}, nil
		},
	}
	handler := NewTaskHandler(usecase)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks?status=in_progress", nil)
	recorder := httptest.NewRecorder()

	handler.List(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}
}

func TestTaskHandlerListInvalidStatusReturns400(t *testing.T) {
	usecase := &usecaseStub{
		listFn: func(_ context.Context, input taskusecase.ListInput) ([]taskdomain.Task, error) {
			if input.Status != "bad" {
				t.Fatalf("unexpected status filter: %q", input.Status)
			}
			return nil, taskusecase.ErrInvalidInput
		},
	}
	handler := NewTaskHandler(usecase)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks?status=bad", nil)
	recorder := httptest.NewRecorder()

	handler.List(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", recorder.Code)
	}
}

func TestTaskHandlerCreateRejectsMultipleJSONObjects(t *testing.T) {
	usecase := &usecaseStub{
		createFn: func(_ context.Context, _ taskusecase.CreateInput) (*taskdomain.Task, error) {
			t.Fatal("usecase.Create must not be called for invalid json body")
			return nil, nil
		},
	}
	handler := NewTaskHandler(usecase)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/tasks",
		strings.NewReader(`{"title":"Task"}{"title":"Task 2"}`),
	)
	recorder := httptest.NewRecorder()

	handler.Create(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "only one JSON object") {
		t.Fatalf("unexpected response: %s", recorder.Body.String())
	}
}

func TestTaskHandlerDeleteMapsUnexpectedErrorTo500(t *testing.T) {
	usecase := &usecaseStub{
		deleteFn: func(_ context.Context, _ int64) error {
			return errors.New("db is down")
		},
	}
	handler := NewTaskHandler(usecase)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/tasks/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	recorder := httptest.NewRecorder()

	handler.Delete(recorder, req)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", recorder.Code)
	}
}
