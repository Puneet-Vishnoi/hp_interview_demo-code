package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/Puneet-Vishnoi/testing/model"
	mocks "github.com/Puneet-Vishnoi/testing/repo"
	"github.com/Puneet-Vishnoi/testing/utils"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateStudentValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		input      model.Student
		statusCode int
	}{
		{
			name:       "valid student",
			input:      model.Student{RollNo: 1, Name: "John", Marks: 8},
			statusCode: http.StatusOK,
		},
		{
			name:       "invalid marks too low",
			input:      model.Student{RollNo: 2, Name: "Alex", Marks: 0},
			statusCode: http.StatusBadRequest,
		},
		{
			name:       "name too short",
			input:      model.Student{RollNo: 3, Name: "A", Marks: 5},
			statusCode: http.StatusBadRequest,
		},
		{
			name:       "missing roll number",
			input:      model.Student{RollNo: 0, Name: "Steve", Marks: 5},
			statusCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(mocks.MockStudentDB)

			if tt.statusCode == http.StatusOK {
				mockRepo.On("CreateTable", mock.Anything).Return(nil)
				mockRepo.On("InsertStudent", mock.Anything, tt.input).Return(nil)
			}

			router := utils.SetupRouter(mockRepo)

			body, _ := json.Marshal(tt.input)
			req, _ := http.NewRequest("POST", "/student", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			resp := httptest.NewRecorder()

			router.ServeHTTP(resp, req)

			assert.Equal(t, tt.statusCode, resp.Code)
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestGetStudentByRollNo(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name         string
		rollNo       string
		expectedCode int
		mockResult   model.Student
		mockError    error
	}{
		{
			name:         "valid student found",
			rollNo:       "1",
			expectedCode: http.StatusOK,
			mockResult:   model.Student{RollNo: 1, Name: "John", Marks: 9},
			mockError:    nil,
		},
		{
			name:         "student not found",
			rollNo:       "2",
			expectedCode: http.StatusNotFound,
			mockResult:   model.Student{},
			mockError:    errors.New("not found"),
		},
		{
			name:         "invalid roll number",
			rollNo:       "abc",
			expectedCode: http.StatusBadRequest,
			mockResult:   model.Student{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(mocks.MockStudentDB)

			if tt.expectedCode != http.StatusBadRequest {
				roll, _ := strconv.Atoi(tt.rollNo)
				mockRepo.On("GetStudentByRollNo", mock.Anything, roll).Return(tt.mockResult, tt.mockError)
			}

			router := utils.SetupRouter(mockRepo)

			req, _ := http.NewRequest("GET", "/student/"+tt.rollNo, nil)
			resp := httptest.NewRecorder()

			router.ServeHTTP(resp, req)

			assert.Equal(t, tt.expectedCode, resp.Code)

			if tt.expectedCode == http.StatusOK {
				var student model.Student
				err := json.NewDecoder(resp.Body).Decode(&student)
				assert.NoError(t, err)
				assert.Equal(t, tt.mockResult, student)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestGetAllStudents(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name         string
		mockResult   []model.Student
		mockError    error
		expectedCode int
	}{
		{
			name: "students found",
			mockResult: []model.Student{
				{RollNo: 1, Name: "John", Marks: 9},
				{RollNo: 2, Name: "Alice", Marks: 7},
			},
			mockError:    nil,
			expectedCode: http.StatusOK,
		},
		{
			name:         "error in fetching",
			mockResult:   nil,
			mockError:    errors.New("db error"),
			expectedCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(mocks.MockStudentDB)

			mockRepo.On("GetAllStudents", mock.Anything).Return(tt.mockResult, tt.mockError)

			router := utils.SetupRouter(mockRepo)

			req, _ := http.NewRequest("GET", "/students", nil)
			resp := httptest.NewRecorder()

			router.ServeHTTP(resp, req)

			assert.Equal(t, tt.expectedCode, resp.Code)
			mockRepo.AssertExpectations(t)
		})
	}
}
