package main

import (
	"fmt"

	"github.com/netizenda/defense/CourseRegistry"
)

func main() {
	reg := CourseRegistry.Registry{
		Students: make(map[uint64]CourseRegistry.Student),
	}

	reg.AddStudent(CourseRegistry.Student{ID: 1, Name: "Danial", Courses: []string{"Go", "Databases"}})
	reg.AddStudent(CourseRegistry.Student{ID: 2, Name: "Sultan", Courses: []string{"Go"}})
	reg.AddStudent(CourseRegistry.Student{ID: 3, Name: "Ali"})

	fmt.Println("Students:")
	for _, s := range reg.ListStudents() {
		fmt.Printf("ID: %d | Name: %s | Courses: %v\n", s.ID, s.Name, s.Courses)
	}

	fmt.Println("\nCourse statistics:")
	for course, count := range reg.CoursesCount() {
		fmt.Printf("%s - %d\n", course, count)
	}
}
