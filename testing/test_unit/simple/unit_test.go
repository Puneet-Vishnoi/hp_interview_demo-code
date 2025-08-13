// repo/student_unit_test.go
package simple

import (
	"context"
	"errors"
	"testing"

	"github.com/Puneet-Vishnoi/testing/model"
	"github.com/Puneet-Vishnoi/testing/repo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateTable(t *testing.T) {
	mockRepo := new(repo.MockStudentDB)
	mockRepo.On("CreateTable", mock.Anything).Return(nil)

	err := mockRepo.CreateTable(context.Background())
	assert.NoError(t, err)

	mockRepo.AssertExpectations(t)
}

func TestInsertStudent(t *testing.T) {
	tests := []struct {
		name      string
		input     model.Student
		mockError error
		expectErr bool
	}{
		{
			name:      "Success",
			input:     model.Student{RollNo: 1, Name: "John", Marks: 8},
			mockError: nil,
			expectErr: false,
		},
		{
			name:      "Failure",
			input:     model.Student{RollNo: 2, Name: "Jane", Marks: 11},
			mockError: errors.New("insert failed"),
			expectErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := new(repo.MockStudentDB)
			mockRepo.On("InsertStudent", mock.Anything, tc.input).Return(tc.mockError)

			err := mockRepo.InsertStudent(context.Background(), tc.input)
			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestGetStudentByRollNo(t *testing.T) {
	tests := []struct {
		name      string
		input     int
		output    model.Student
		mockError error
		expectErr bool
	}{
		{
			name:      "Success",
			input:     1,
			output:    model.Student{RollNo: 1, Name: "Alice", Marks: 9},
			mockError: nil,
			expectErr: false,
		},
		{
			name:      "Not Found",
			input:     2,
			output:    model.Student{},
			mockError: errors.New("not found"),
			expectErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := new(repo.MockStudentDB)
			mockRepo.On("GetStudentByRollNo", mock.Anything, tc.input).Return(tc.output, tc.mockError)

			result, err := mockRepo.GetStudentByRollNo(context.Background(), tc.input)
			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.output, result)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestGetAllStudents(t *testing.T) {
	tests := []struct {
		name       string
		mockResult []model.Student
		mockError  error
		expectErr  bool
	}{
		{
			name: "Success",
			mockResult: []model.Student{
				{RollNo: 1, Name: "A", Marks: 5},
				{RollNo: 2, Name: "B", Marks: 8},
			},
			mockError: nil,
			expectErr: false,
		},
		{
			name:       "Error",
			mockResult: nil,
			mockError:  errors.New("db error"),
			expectErr:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := new(repo.MockStudentDB)
			mockRepo.On("GetAllStudents", mock.Anything).Return(tc.mockResult, tc.mockError)

			result, err := mockRepo.GetAllStudents(context.Background())
			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.mockResult, result)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}
