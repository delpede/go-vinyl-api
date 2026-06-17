package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/delpede/go-vinyl-api/internal/api/generated"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type fakeRecordStore struct {
	t            *testing.T
	queryRowFunc func(context.Context, string, ...any) pgx.Row
	queryRowCall int
}

func (f *fakeRecordStore) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	f.t.Helper()
	f.t.Fatalf("unexpected Exec call")
	return pgconn.CommandTag{}, nil
}

func (f *fakeRecordStore) Query(context.Context, string, ...any) (pgx.Rows, error) {
	f.t.Helper()
	f.t.Fatalf("unexpected Query call")
	return nil, nil
}

func (f *fakeRecordStore) QueryRow(ctx context.Context, query string, args ...any) pgx.Row {
	f.t.Helper()
	f.queryRowCall++
	if f.queryRowFunc == nil {
		f.t.Fatalf("unexpected QueryRow call")
	}
	return f.queryRowFunc(ctx, query, args...)
}

type fakeRow struct {
	values []any
	err    error
}

func (r fakeRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	if len(dest) != len(r.values) {
		return fmt.Errorf("scan destination count %d does not match value count %d", len(dest), len(r.values))
	}

	for i, target := range dest {
		targetValue := reflect.ValueOf(target)
		if targetValue.Kind() != reflect.Pointer || targetValue.IsNil() {
			return fmt.Errorf("scan destination %d must be a non-nil pointer", i)
		}

		value := reflect.ValueOf(r.values[i])
		if !value.Type().AssignableTo(targetValue.Elem().Type()) {
			if !value.Type().ConvertibleTo(targetValue.Elem().Type()) {
				return fmt.Errorf("scan value %d of type %T cannot be assigned to %T", i, r.values[i], target)
			}
			value = value.Convert(targetValue.Elem().Type())
		}
		targetValue.Elem().Set(value)
	}

	return nil
}

func setupTestRouter(store recordStore) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	generated.RegisterHandlers(router, &Server{DB: store})
	return router
}

func performJSONRequest(router *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	return recorder
}

func requireErrorResponse(t *testing.T, recorder *httptest.ResponseRecorder) {
	t.Helper()

	var response map[string]string
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("response body was not JSON: %v", err)
	}
	if response["error"] == "" {
		t.Fatalf("expected non-empty error response, got %q", recorder.Body.String())
	}
}

func TestPostRecordsRejectsMissingAndBlankRequiredFields(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "missing title",
			body: `{"artist":"Radiohead"}`,
		},
		{
			name: "missing artist",
			body: `{"title":"OK Computer"}`,
		},
		{
			name: "blank title",
			body: `{"title":"   ","artist":"Radiohead"}`,
		},
		{
			name: "blank artist",
			body: `{"title":"OK Computer","artist":"\t"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeRecordStore{t: t}
			router := setupTestRouter(store)

			recorder := performJSONRequest(router, http.MethodPost, "/records", tt.body)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400, got %d with body %q", recorder.Code, recorder.Body.String())
			}
			requireErrorResponse(t, recorder)
			if store.queryRowCall != 0 {
				t.Fatalf("expected validation failure before database write, got %d QueryRow calls", store.queryRowCall)
			}
		})
	}
}

func TestPutRecordsRejectsMissingAndBlankRequiredFields(t *testing.T) {
	recordID := "f70d7a28-3c2a-4a42-a5c6-cf9e7bc8a721"
	tests := []struct {
		name string
		body string
	}{
		{
			name: "missing title",
			body: `{"artist":"Radiohead"}`,
		},
		{
			name: "missing artist",
			body: `{"title":"OK Computer"}`,
		},
		{
			name: "blank title",
			body: `{"title":"","artist":"Radiohead"}`,
		},
		{
			name: "blank artist",
			body: `{"title":"OK Computer","artist":"   "}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeRecordStore{t: t}
			router := setupTestRouter(store)

			recorder := performJSONRequest(router, http.MethodPut, "/records/"+recordID, tt.body)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400, got %d with body %q", recorder.Code, recorder.Body.String())
			}
			requireErrorResponse(t, recorder)
			if store.queryRowCall != 0 {
				t.Fatalf("expected validation failure before database write, got %d QueryRow calls", store.queryRowCall)
			}
		})
	}
}

func TestPostRecordsAcceptsValidRequiredFields(t *testing.T) {
	recordID := uuid.MustParse("f70d7a28-3c2a-4a42-a5c6-cf9e7bc8a721")
	createdAt := time.Date(2026, 6, 17, 10, 30, 0, 0, time.UTC)
	updatedAt := createdAt

	store := &fakeRecordStore{t: t}
	store.queryRowFunc = func(_ context.Context, _ string, args ...any) pgx.Row {
		if len(args) != 2 {
			t.Fatalf("expected 2 query args, got %d", len(args))
		}
		if args[0] != "  OK Computer  " {
			t.Fatalf("expected title to be preserved, got %#v", args[0])
		}
		if args[1] != "Radiohead" {
			t.Fatalf("expected artist arg Radiohead, got %#v", args[1])
		}

		return fakeRow{values: []any{
			recordID,
			args[0],
			args[1],
			createdAt,
			updatedAt,
		}}
	}

	router := setupTestRouter(store)
	recorder := performJSONRequest(router, http.MethodPost, "/records", `{"title":"  OK Computer  ","artist":"Radiohead"}`)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d with body %q", recorder.Code, recorder.Body.String())
	}
	if store.queryRowCall != 1 {
		t.Fatalf("expected one database write, got %d QueryRow calls", store.queryRowCall)
	}

	var response map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("response body was not JSON: %v", err)
	}
	if response["title"] != "  OK Computer  " {
		t.Fatalf("expected title to be preserved in response, got %#v", response["title"])
	}
	if response["artist"] != "Radiohead" {
		t.Fatalf("expected artist Radiohead in response, got %#v", response["artist"])
	}
}

func TestPutRecordsAcceptsValidRequiredFields(t *testing.T) {
	recordID := uuid.MustParse("f70d7a28-3c2a-4a42-a5c6-cf9e7bc8a721")
	createdAt := time.Date(2026, 6, 17, 10, 30, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Minute)

	store := &fakeRecordStore{t: t}
	store.queryRowFunc = func(_ context.Context, _ string, args ...any) pgx.Row {
		if len(args) != 3 {
			t.Fatalf("expected 3 query args, got %d", len(args))
		}
		if args[0] != "In Rainbows" {
			t.Fatalf("expected title arg In Rainbows, got %#v", args[0])
		}
		if args[1] != "  Radiohead  " {
			t.Fatalf("expected artist to be preserved, got %#v", args[1])
		}
		if args[2] != recordID {
			t.Fatalf("expected id arg %s, got %#v", recordID, args[2])
		}

		return fakeRow{values: []any{
			recordID,
			args[0],
			args[1],
			createdAt,
			updatedAt,
		}}
	}

	router := setupTestRouter(store)
	recorder := performJSONRequest(router, http.MethodPut, "/records/"+recordID.String(), `{"title":"In Rainbows","artist":"  Radiohead  "}`)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d with body %q", recorder.Code, recorder.Body.String())
	}
	if store.queryRowCall != 1 {
		t.Fatalf("expected one database update, got %d QueryRow calls", store.queryRowCall)
	}

	var response map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("response body was not JSON: %v", err)
	}
	if response["title"] != "In Rainbows" {
		t.Fatalf("expected title In Rainbows in response, got %#v", response["title"])
	}
	if response["artist"] != "  Radiohead  " {
		t.Fatalf("expected artist to be preserved in response, got %#v", response["artist"])
	}
}
