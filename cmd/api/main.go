package main

import (
	"context"
	"errors"
	"strings"

	"github.com/delpede/go-vinyl-api/internal/api/generated"
	"github.com/delpede/go-vinyl-api/internal/db"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type recordStore interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

type Server struct {
	DB recordStore
}

type recordScanner interface {
	Scan(dest ...any) error
}

func validateRecordRequiredFields(title, artist string) error {
	switch {
	case strings.TrimSpace(title) == "":
		return errors.New("title is required")
	case strings.TrimSpace(artist) == "":
		return errors.New("artist is required")
	default:
		return nil
	}
}

func optionalStringArg(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func optionalIntArg(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}

func stringPtr(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func intPtr(value pgtype.Int4) *int {
	if !value.Valid {
		return nil
	}
	result := int(value.Int32)
	return &result
}

func scanRecord(scanner recordScanner) (generated.Record, error) {
	var record generated.Record
	var label pgtype.Text
	var format pgtype.Text
	var releaseYear pgtype.Int4
	var country pgtype.Text
	var condition pgtype.Text
	var notes pgtype.Text

	err := scanner.Scan(
		&record.Id,
		&record.Title,
		&record.Artist,
		&label,
		&format,
		&releaseYear,
		&country,
		&condition,
		&notes,
		&record.CreatedAt,
		&record.UpdatedAt,
	)
	if err != nil {
		return record, err
	}

	record.Label = stringPtr(label)
	record.Format = stringPtr(format)
	record.ReleaseYear = intPtr(releaseYear)
	record.Country = stringPtr(country)
	record.Condition = stringPtr(condition)
	record.Notes = stringPtr(notes)

	return record, nil
}

func (s *Server) GetRecords(c *gin.Context, params generated.GetRecordsParams) {
	query := `
			SELECT id, title, artist, label, format, release_year, country, condition, notes, created_at, updated_at
			FROM records
	`
	args := []any{}

	if params.Q != nil && *params.Q != "" {
		query += `
			WHERE title ILIKE $1 OR artist ILIKE $1 OR label ILIKE $1 OR notes ILIKE $1
			`
		args = append(args, "%"+*params.Q+"%")
	}

	query += `
		ORDER BY created_at DESC
	`

	rows, err := s.DB.Query(context.Background(), query, args...)
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}
	defer rows.Close()

	records := []generated.Record{}
	for rows.Next() {
		record, err := scanRecord(rows)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		records = append(records, record)
	}

	c.JSON(200, records)
}

func (s *Server) PostRecords(c *gin.Context) {
	var req generated.CreateRecordRequest

	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := validateRecordRequiredFields(req.Title, req.Artist); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	var record generated.Record
	record, err := scanRecord(s.DB.QueryRow(
		context.Background(),
		`
			INSERT INTO records (
				title,
				artist,
				label,
				format,
				release_year,
				country,
				condition,
				notes
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id, title, artist, label, format, release_year, country, condition, notes, created_at, updated_at
			`,
		req.Title,
		req.Artist,
		optionalStringArg(req.Label),
		optionalStringArg(req.Format),
		optionalIntArg(req.ReleaseYear),
		optionalStringArg(req.Country),
		optionalStringArg(req.Condition),
		optionalStringArg(req.Notes),
	))

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, record)
}

func (s *Server) GetRecordsId(c *gin.Context, id generated.RecordId) {
	record, err := scanRecord(s.DB.QueryRow(
		context.Background(),
		`
			SELECT id, title, artist, label, format, release_year, country, condition, notes, created_at, updated_at
			FROM records
			WHERE id = $1
			`,
		id,
	))

	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(404, gin.H{"error": "record not found"})
			return
		}

		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, record)
}

func (s *Server) PutRecordsId(c *gin.Context, id generated.RecordId) {
	var req generated.UpdateRecordRequest

	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := validateRecordRequiredFields(req.Title, req.Artist); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	var record generated.Record
	record, err := scanRecord(s.DB.QueryRow(
		context.Background(),
		`
			UPDATE records
			SET
				title = $1,
				artist = $2,
				label = $3,
				format = $4,
				release_year = $5,
				country = $6,
				condition = $7,
				notes = $8,
				updated_at = NOW()
			WHERE id = $9
			RETURNING id, title, artist, label, format, release_year, country, condition, notes, created_at, updated_at
			`,
		req.Title,
		req.Artist,
		optionalStringArg(req.Label),
		optionalStringArg(req.Format),
		optionalIntArg(req.ReleaseYear),
		optionalStringArg(req.Country),
		optionalStringArg(req.Condition),
		optionalStringArg(req.Notes),
		id,
	))

	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(404, gin.H{"error": "record not found"})
			return
		}

		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, record)
}

func (s *Server) DeleteRecordsId(c *gin.Context, id generated.RecordId) {
	commandTag, err := s.DB.Exec(
		context.Background(),
		`
		DELETE FROM records
		WHERE id = $1
		`,
		id,
	)

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	if commandTag.RowsAffected() == 0 {
		c.JSON(404, gin.H{"error": "record not found"})
		return
	}

	c.Status(204)
}

func main() {
	router := gin.Default()

	dbpool, err := db.New()
	if err != nil {
		panic(err)
	}

	server := &Server{
		DB: dbpool,
	}
	generated.RegisterHandlers(router, server)

	router.Run(":8080")
}
