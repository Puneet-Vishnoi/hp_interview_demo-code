package repo

import (
	"context"

	"github.com/Puneet-Vishnoi/testing/model"
	"github.com/stretchr/testify/mock"
)

type MockStudentDB struct {
    mock.Mock
}

func (m *MockStudentDB) InsertStudent(ctx context.Context, student model.Student) error {
    args := m.Called(ctx, student)
    return args.Error(0)
}

func (m *MockStudentDB) CreateTable(ctx context.Context) error {
    return m.Called(ctx).Error(0)
}

func (m *MockStudentDB) GetStudentByRollNo(ctx context.Context, rollNo int) (model.Student, error) {
    args := m.Called(ctx, rollNo)
    return args.Get(0).(model.Student), args.Error(1) //is short hand for
   // or
   //    return args.Get(0).(model.Student), args.Get(1).(error)
}

func (m *MockStudentDB) GetAllStudents(ctx context.Context) ([]model.Student, error) {
    args := m.Called(ctx)
    return args.Get(0).([]model.Student), args.Error(1)
}


func (m *MockStudentDB) TruncateTable(ctx context.Context) error {
	args := m.Called(ctx)
    return args.Error(0)
}