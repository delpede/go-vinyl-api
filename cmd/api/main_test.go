package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/delpede/go-vinyl-api/internal/api/generated"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type fakeRecordStore struct {
	t            *testing.T
	queryFunc    func(context.Context, string, ...any) (pgx.Rows, error)
	queryRowFunc func(context.Context, string, ...any) pgx.Row
	queryCall    int
	queryRowCall int
}

func (f *fakeRecordStore) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	f.t.Helper()
	f.t.Fatalf("unexpected Exec call")
	return pgconn.CommandTag{}, nil
}

func (f *fakeRecordStore) Query(ctx context.Context, query string, args ...any) (pgx.Rows, error) {
	f.t.Helper()
	f.queryCall++
	if f.queryFunc == nil {
		f.t.Fatalf("unexpected Query call")
	}
	return f.queryFunc(ctx, query, args...)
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

type fakeRows struct {
	rows   []fakeRow
	index  int
	closed bool
	err    error
}

func (r *fakeRows) Close() {
	r.closed = true
}

func (r *fakeRows) Err() error {
	return r.err
}

func (r *fakeRows) CommandTag() pgconn.CommandTag {
	return pgconn.CommandTag{}
}

func (r *fakeRows) FieldDescriptions() []pgconn.FieldDescription {
	return nil
}

func (r *fakeRows) Next() bool {
	if r.err != nil || r.index >= len(r.rows) {
		r.closed = true
		return false
	}
	r.index++
	return true
}

func (r *fakeRows) Scan(dest ...any) error {
	if r.index == 0 || r.index > len(r.rows) {
		return fmt.Errorf("Scan called without current row")
	}
	return r.rows[r.index-1].Scan(dest...)
}

func (r *fakeRows) Values() ([]any, error) {
	if r.index == 0 || r.index > len(r.rows) {
		return nil, fmt.Errorf("Values called without current row")
	}
	return r.rows[r.index-1].values, nil
}

func (r *fakeRows) RawValues() [][]byte {
	return nil
}

func (r *fakeRows) Conn() *pgx.Conn {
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

func testStringPtr(value string) *string {
	return &value
}

func testIntPtr(value int) *int {
	return &value
}

func testText(value *string) pgtype.Text {
	if value == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *value, Valid: true}
}

func testInt4(value *int) pgtype.Int4 {
	if value == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*value), Valid: true}
}

func recordRowValues(
	id uuid.UUID,
	title string,
	artist string,
	label *string,
	format *string,
	releaseYear *int,
	country *string,
	condition *string,
	notes *string,
	createdAt time.Time,
	updatedAt time.Time,
) []any {
	return []any{
		id,
		title,
		artist,
		testText(label),
		testText(format),
		testInt4(releaseYear),
		testText(country),
		testText(condition),
		testText(notes),
		createdAt,
		updatedAt,
	}
}

func requireNoMetadataFields(t *testing.T, response map[string]any) {
	t.Helper()

	for _, field := range []string{"label", "format", "releaseYear", "country", "condition", "notes"} {
		if _, ok := response[field]; ok {
			t.Fatalf("expected %s to be omitted when metadata is absent, got response %#v", field, response)
		}
	}
}

func requireMetadataFields(t *testing.T, response map[string]any) {
	t.Helper()

	expected := map[string]any{
		"label":       "Parlophone",
		"format":      "LP",
		"releaseYear": float64(1997),
		"country":     "UK",
		"condition":   "Very Good Plus",
		"notes":       "Gatefold pressing",
	}

	for field, value := range expected {
		if response[field] != value {
			t.Fatalf("expected %s %v, got %#v in response %#v", field, value, response[field], response)
		}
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
		if len(args) != 8 {
			t.Fatalf("expected 8 query args, got %d", len(args))
		}
		if args[0] != "  OK Computer  " {
			t.Fatalf("expected title to be preserved, got %#v", args[0])
		}
		if args[1] != "Radiohead" {
			t.Fatalf("expected artist arg Radiohead, got %#v", args[1])
		}
		for i, arg := range args[2:] {
			if arg != nil {
				t.Fatalf("expected optional arg %d to be nil, got %#v", i+2, arg)
			}
		}

		return fakeRow{values: recordRowValues(recordID, args[0].(string), args[1].(string), nil, nil, nil, nil, nil, nil, createdAt, updatedAt)}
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
	requireNoMetadataFields(t, response)
}

func TestPutRecordsAcceptsValidRequiredFields(t *testing.T) {
	recordID := uuid.MustParse("f70d7a28-3c2a-4a42-a5c6-cf9e7bc8a721")
	createdAt := time.Date(2026, 6, 17, 10, 30, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Minute)

	store := &fakeRecordStore{t: t}
	store.queryRowFunc = func(_ context.Context, _ string, args ...any) pgx.Row {
		if len(args) != 9 {
			t.Fatalf("expected 9 query args, got %d", len(args))
		}
		if args[0] != "In Rainbows" {
			t.Fatalf("expected title arg In Rainbows, got %#v", args[0])
		}
		if args[1] != "  Radiohead  " {
			t.Fatalf("expected artist to be preserved, got %#v", args[1])
		}
		for i, arg := range args[2:8] {
			if arg != nil {
				t.Fatalf("expected optional arg %d to be nil, got %#v", i+2, arg)
			}
		}
		if args[8] != recordID {
			t.Fatalf("expected id arg %s, got %#v", recordID, args[8])
		}

		return fakeRow{values: recordRowValues(recordID, args[0].(string), args[1].(string), nil, nil, nil, nil, nil, nil, createdAt, updatedAt)}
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
	requireNoMetadataFields(t, response)
}

func TestPostRecordsPersistsAndReturnsOptionalMetadata(t *testing.T) {
	recordID := uuid.MustParse("f70d7a28-3c2a-4a42-a5c6-cf9e7bc8a721")
	createdAt := time.Date(2026, 6, 17, 10, 30, 0, 0, time.UTC)
	updatedAt := createdAt

	label := testStringPtr("Parlophone")
	format := testStringPtr("LP")
	releaseYear := testIntPtr(1997)
	country := testStringPtr("UK")
	condition := testStringPtr("Very Good Plus")
	notes := testStringPtr("Gatefold pressing")

	store := &fakeRecordStore{t: t}
	store.queryRowFunc = func(_ context.Context, _ string, args ...any) pgx.Row {
		if len(args) != 8 {
			t.Fatalf("expected 8 query args, got %d", len(args))
		}
		expected := []any{
			"OK Computer",
			"Radiohead",
			*label,
			*format,
			*releaseYear,
			*country,
			*condition,
			*notes,
		}
		if !reflect.DeepEqual(args, expected) {
			t.Fatalf("expected args %#v, got %#v", expected, args)
		}

		return fakeRow{values: recordRowValues(recordID, args[0].(string), args[1].(string), label, format, releaseYear, country, condition, notes, createdAt, updatedAt)}
	}

	router := setupTestRouter(store)
	recorder := performJSONRequest(router, http.MethodPost, "/records", `{
		"title":"OK Computer",
		"artist":"Radiohead",
		"label":"Parlophone",
		"format":"LP",
		"releaseYear":1997,
		"country":"UK",
		"condition":"Very Good Plus",
		"notes":"Gatefold pressing"
	}`)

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
	requireMetadataFields(t, response)
}

func TestPutRecordsPersistsAndReturnsOptionalMetadata(t *testing.T) {
	recordID := uuid.MustParse("f70d7a28-3c2a-4a42-a5c6-cf9e7bc8a721")
	createdAt := time.Date(2026, 6, 17, 10, 30, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Minute)

	label := testStringPtr("Parlophone")
	format := testStringPtr("LP")
	releaseYear := testIntPtr(1997)
	country := testStringPtr("UK")
	condition := testStringPtr("Very Good Plus")
	notes := testStringPtr("Gatefold pressing")

	store := &fakeRecordStore{t: t}
	store.queryRowFunc = func(_ context.Context, _ string, args ...any) pgx.Row {
		if len(args) != 9 {
			t.Fatalf("expected 9 query args, got %d", len(args))
		}
		expected := []any{
			"OK Computer",
			"Radiohead",
			*label,
			*format,
			*releaseYear,
			*country,
			*condition,
			*notes,
			recordID,
		}
		if !reflect.DeepEqual(args, expected) {
			t.Fatalf("expected args %#v, got %#v", expected, args)
		}

		return fakeRow{values: recordRowValues(recordID, args[0].(string), args[1].(string), label, format, releaseYear, country, condition, notes, createdAt, updatedAt)}
	}

	router := setupTestRouter(store)
	recorder := performJSONRequest(router, http.MethodPut, "/records/"+recordID.String(), `{
		"title":"OK Computer",
		"artist":"Radiohead",
		"label":"Parlophone",
		"format":"LP",
		"releaseYear":1997,
		"country":"UK",
		"condition":"Very Good Plus",
		"notes":"Gatefold pressing"
	}`)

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
	requireMetadataFields(t, response)
}

func TestGetRecordsReturnsMetadataFieldsWhenPresent(t *testing.T) {
	recordID := uuid.MustParse("f70d7a28-3c2a-4a42-a5c6-cf9e7bc8a721")
	createdAt := time.Date(2026, 6, 17, 10, 30, 0, 0, time.UTC)
	updatedAt := createdAt

	store := &fakeRecordStore{t: t}
	store.queryFunc = func(_ context.Context, _ string, args ...any) (pgx.Rows, error) {
		if len(args) != 0 {
			t.Fatalf("expected no query args, got %#v", args)
		}

		return &fakeRows{rows: []fakeRow{
			{values: recordRowValues(
				recordID,
				"OK Computer",
				"Radiohead",
				testStringPtr("Parlophone"),
				testStringPtr("LP"),
				testIntPtr(1997),
				testStringPtr("UK"),
				testStringPtr("Very Good Plus"),
				testStringPtr("Gatefold pressing"),
				createdAt,
				updatedAt,
			)},
		}}, nil
	}

	router := setupTestRouter(store)
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/records", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d with body %q", recorder.Code, recorder.Body.String())
	}
	if store.queryCall != 1 {
		t.Fatalf("expected one list query, got %d Query calls", store.queryCall)
	}

	var response []map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("response body was not JSON: %v", err)
	}
	if len(response) != 1 {
		t.Fatalf("expected one record, got %d", len(response))
	}
	requireMetadataFields(t, response[0])
}

func TestGetRecordByIDReturnsMetadataFieldsWhenPresent(t *testing.T) {
	recordID := uuid.MustParse("f70d7a28-3c2a-4a42-a5c6-cf9e7bc8a721")
	createdAt := time.Date(2026, 6, 17, 10, 30, 0, 0, time.UTC)
	updatedAt := createdAt

	store := &fakeRecordStore{t: t}
	store.queryRowFunc = func(_ context.Context, _ string, args ...any) pgx.Row {
		if len(args) != 1 {
			t.Fatalf("expected one query arg, got %d", len(args))
		}
		if args[0] != recordID {
			t.Fatalf("expected id arg %s, got %#v", recordID, args[0])
		}

		return fakeRow{values: recordRowValues(
			recordID,
			"OK Computer",
			"Radiohead",
			testStringPtr("Parlophone"),
			testStringPtr("LP"),
			testIntPtr(1997),
			testStringPtr("UK"),
			testStringPtr("Very Good Plus"),
			testStringPtr("Gatefold pressing"),
			createdAt,
			updatedAt,
		)}
	}

	router := setupTestRouter(store)
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/records/"+recordID.String(), nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d with body %q", recorder.Code, recorder.Body.String())
	}
	if store.queryRowCall != 1 {
		t.Fatalf("expected one get-by-id query, got %d QueryRow calls", store.queryRowCall)
	}

	var response map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("response body was not JSON: %v", err)
	}
	requireMetadataFields(t, response)
}

func TestGetRecordsSearchesTitleArtistLabelAndNotes(t *testing.T) {
	recordID := uuid.MustParse("f70d7a28-3c2a-4a42-a5c6-cf9e7bc8a721")
	createdAt := time.Date(2026, 6, 17, 10, 30, 0, 0, time.UTC)
	updatedAt := createdAt

	store := &fakeRecordStore{t: t}
	store.queryFunc = func(_ context.Context, query string, args ...any) (pgx.Rows, error) {
		for _, field := range []string{"title", "artist", "label", "notes"} {
			expected := field + " ILIKE $1"
			if !strings.Contains(query, expected) {
				t.Fatalf("expected search query to contain %q, got %s", expected, query)
			}
		}
		if len(args) != 1 || args[0] != "%Parlophone%" {
			t.Fatalf("expected query arg %%Parlophone%%, got %#v", args)
		}

		return &fakeRows{rows: []fakeRow{
			{values: recordRowValues(
				recordID,
				"OK Computer",
				"Radiohead",
				testStringPtr("Parlophone"),
				testStringPtr("LP"),
				testIntPtr(1997),
				testStringPtr("UK"),
				testStringPtr("Very Good Plus"),
				testStringPtr("Gatefold pressing"),
				createdAt,
				updatedAt,
			)},
		}}, nil
	}

	router := setupTestRouter(store)
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/records?q=Parlophone", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d with body %q", recorder.Code, recorder.Body.String())
	}

	var response []map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("response body was not JSON: %v", err)
	}
	if len(response) != 1 {
		t.Fatalf("expected one record, got %d", len(response))
	}
	requireMetadataFields(t, response[0])
}

func TestGetRecordsSearchReturnsNotesMatches(t *testing.T) {
	recordID := uuid.MustParse("f70d7a28-3c2a-4a42-a5c6-cf9e7bc8a721")
	createdAt := time.Date(2026, 6, 17, 10, 30, 0, 0, time.UTC)
	updatedAt := createdAt

	store := &fakeRecordStore{t: t}
	store.queryFunc = func(_ context.Context, _ string, args ...any) (pgx.Rows, error) {
		if len(args) != 1 || args[0] != "%Gatefold%" {
			t.Fatalf("expected query arg %%Gatefold%%, got %#v", args)
		}

		return &fakeRows{rows: []fakeRow{
			{values: recordRowValues(
				recordID,
				"OK Computer",
				"Radiohead",
				testStringPtr("Parlophone"),
				testStringPtr("LP"),
				testIntPtr(1997),
				testStringPtr("UK"),
				testStringPtr("Very Good Plus"),
				testStringPtr("Gatefold pressing"),
				createdAt,
				updatedAt,
			)},
		}}, nil
	}

	router := setupTestRouter(store)
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/records?q=Gatefold", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d with body %q", recorder.Code, recorder.Body.String())
	}

	var response []map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("response body was not JSON: %v", err)
	}
	if len(response) != 1 {
		t.Fatalf("expected one record, got %d", len(response))
	}
	requireMetadataFields(t, response[0])
}

func TestGetRecordsSearchReturnsEmptyArrayWhenNothingMatches(t *testing.T) {
	store := &fakeRecordStore{t: t}
	store.queryFunc = func(_ context.Context, _ string, args ...any) (pgx.Rows, error) {
		if len(args) != 1 || args[0] != "%missing%" {
			t.Fatalf("expected query arg %%missing%%, got %#v", args)
		}
		return &fakeRows{}, nil
	}

	router := setupTestRouter(store)
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/records?q=missing", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d with body %q", recorder.Code, recorder.Body.String())
	}
	if recorder.Body.String() != "[]" {
		t.Fatalf("expected empty JSON array, got %q", recorder.Body.String())
	}
}

func TestGetRecordsEmptySearchTermReturnsAllRecords(t *testing.T) {
	recordID := uuid.MustParse("f70d7a28-3c2a-4a42-a5c6-cf9e7bc8a721")
	createdAt := time.Date(2026, 6, 17, 10, 30, 0, 0, time.UTC)
	updatedAt := createdAt

	store := &fakeRecordStore{t: t}
	store.queryFunc = func(_ context.Context, _ string, args ...any) (pgx.Rows, error) {
		if len(args) != 0 {
			t.Fatalf("expected empty search term to return all records without query args, got %#v", args)
		}

		return &fakeRows{rows: []fakeRow{
			{values: recordRowValues(
				recordID,
				"OK Computer",
				"Radiohead",
				nil,
				nil,
				nil,
				nil,
				nil,
				nil,
				createdAt,
				updatedAt,
			)},
		}}, nil
	}

	router := setupTestRouter(store)
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/records?q=", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d with body %q", recorder.Code, recorder.Body.String())
	}

	var response []map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("response body was not JSON: %v", err)
	}
	if len(response) != 1 {
		t.Fatalf("expected all records for empty search term, got %d", len(response))
	}
	requireNoMetadataFields(t, response[0])
}
