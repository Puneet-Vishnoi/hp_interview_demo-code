package utils

import (
	"net/http"
	"strconv"

	"github.com/Puneet-Vishnoi/testing/model"
	"github.com/Puneet-Vishnoi/testing/repo"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func SetupRouter(studentRepo repo.StudentDB) *gin.Engine {
	r := gin.Default()

	r.POST("/student", func(c *gin.Context) {
		var student model.Student

		if err := c.ShouldBindJSON(&student); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
			return
		}

		if err := validate.Struct(student); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"validation_error": err.Error()})
			return
		}

		ctx := c.Request.Context()

		if err := studentRepo.CreateTable(ctx); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Table creation failed"})
			return
		}

		if err := studentRepo.InsertStudent(ctx, student); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"msg": "Insert failed", "error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Student inserted successfully"})
	})

	r.GET("/student/:roll_no", func(c *gin.Context) {
		rollNo, err := strconv.Atoi(c.Param("roll_no"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid roll number"})
			return
		}

		ctx := c.Request.Context()
		student, err := studentRepo.GetStudentByRollNo(ctx, rollNo)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
			return
		}

		c.JSON(http.StatusOK, student)
	})

	r.GET("/students", func(c *gin.Context) {
		ctx := c.Request.Context()
		students, err := studentRepo.GetAllStudents(ctx)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to fetch students"})
			return
		}

		c.JSON(http.StatusOK, students)
	})
	return r
}
