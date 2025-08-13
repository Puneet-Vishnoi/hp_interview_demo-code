package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/Puneet-Vishnoi/testing/db"
	"github.com/Puneet-Vishnoi/testing/model"
	"github.com/Puneet-Vishnoi/testing/repo"
	"github.com/Puneet-Vishnoi/testing/utils"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

var testRepo repo.StudentDB

func TestMain(m *testing.M) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn := db.Connection(ctx)
	defer conn.Close(ctx)

	testRepo = repo.NewPostgresAdapter(conn)

	// (Re)create the table before starting
	err := testRepo.CreateTable(ctx)
	if err != nil {
		panic("failed to create student table: " + err.Error())
	}

	m.Run()
}

// Cleanup helper to truncate table
func resetTable(t *testing.T) {
	ctx := context.Background()
	err := testRepo.TruncateTable(ctx) // You must implement this in your repo
	if err != nil {
		t.Fatalf("failed to reset table: %v", err)
	}
}

// Helper to encode a value to JSON and return an io.Reader for request body
func jsonBody(v interface{}) *bytes.Buffer {
	buf := new(bytes.Buffer)
	err := json.NewEncoder(buf).Encode(v)
	if err != nil {
		panic("failed to encode json body: " + err.Error())
	}
	return buf
}

func jsonBodyOr(v interface{}) bytes.Buffer {
	var buf  bytes.Buffer
	err := json.NewEncoder(&buf).Encode(v)
	if err != nil {
		panic("failed to encode json body: " + err.Error())
	}
	return buf
}
func TestInsertAndFetchStudentIntegration(t *testing.T) {
	resetTable(t)

	gin.SetMode(gin.TestMode)
	router := utils.SetupRouter(testRepo)

	tests := []struct {
		name         string
		student      model.Student
		expectedCode int
		validate     bool
	}{
		{
			name:         "Insert Valid Student",
			student:      model.Student{RollNo: 10, Name: "David", Marks: 9},
			expectedCode: http.StatusOK,
			validate:     true,
		},
		{
			name:         "Insert Invalid Marks",
			student:      model.Student{RollNo: 11, Name: "Eve", Marks: 0},
			expectedCode: http.StatusBadRequest,
			validate:     false,
		},
		{
			name:         "Insert Short Name",
			student:      model.Student{RollNo: 12, Name: "A", Marks: 7},
			expectedCode: http.StatusBadRequest,
			validate:     false,
		},
		{
			name:         "Insert Missing RollNo",
			student:      model.Student{RollNo: 0, Name: "Ben", Marks: 6},
			expectedCode: http.StatusBadRequest,
			validate:     false,
		},
		{
			name:         "Insert Duplicate RollNo",
			student:      model.Student{RollNo: 10, Name: "Duplicate", Marks: 8},
			expectedCode: http.StatusInternalServerError,
			validate:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("POST", "/student", jsonBody(tt.student))
			req.Header.Set("Content-Type", "application/json")
			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)

			assert.Equal(t, tt.expectedCode, resp.Code)

			if tt.validate {
				getReq, _ := http.NewRequest("GET", "/student/"+strconv.Itoa(tt.student.RollNo), nil)
				getResp := httptest.NewRecorder()
				router.ServeHTTP(getResp, getReq)

				assert.Equal(t, http.StatusOK, getResp.Code)

				var result model.Student
				err := json.NewDecoder(getResp.Body).Decode(&result)
				assert.NoError(t, err)
				assert.Equal(t, tt.student.RollNo, result.RollNo)
				assert.Equal(t, tt.student.Name, result.Name)
				assert.Equal(t, tt.student.Marks, result.Marks)
			}
		})
	}
}

func TestListStudents(t *testing.T) {
	resetTable(t)
	router := utils.SetupRouter(testRepo)

	// Add 2 students
	students := []model.Student{
		{RollNo: 101, Name: "Alice", Marks: 8},
		{RollNo: 102, Name: "Bob", Marks: 7},
	}

	for _, s := range students {
		req, _ := http.NewRequest("POST", "/student", jsonBody(s))
		req.Header.Set("Content-Type", "application/json")
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
		assert.Equal(t, http.StatusOK, resp.Code)
	}

	// List API
	req, _ := http.NewRequest("GET", "/students", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var list []model.Student
	err := json.NewDecoder(resp.Body).Decode(&list)
	assert.NoError(t, err)
	assert.Len(t, list, 2)
}
