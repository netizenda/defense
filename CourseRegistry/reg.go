package CourseRegistry

import "errors"

type Student struct {
	ID      uint64
	Name    string
	Courses []string
}

type Registry struct {
	Students map[uint64]Student
}

func (r *Registry) AddStudent(s Student) error {
	if s.Name == "" {
		return errors.New("name is empty")
	}
	if _, ok := r.Students[s.ID]; ok {
		return errors.New("student already exists")
	}
	r.Students[s.ID] = s
	return nil
}

func (r *Registry) EnrollCourse(id uint64, course string) error {
	student, ok := r.Students[id]
	if !ok {
		return errors.New("student not found")
	}
	if course == "" {
		return errors.New("course is empty")
	}

	for _, c := range student.Courses {
		if c == course {
			return errors.New("course already added")
		}
	}

	student.Courses = append(student.Courses, course)
	r.Students[id] = student
	return nil
}

func (r *Registry) RemoveCourse(id uint64, course string) error {
	student, ok := r.Students[id]
	if !ok {
		return errors.New("student not found")
	}

	for i, c := range student.Courses {
		if c == course {
			student.Courses = append(student.Courses[:i], student.Courses[i+1:]...)
			r.Students[id] = student
			return nil
		}
	}

	return errors.New("course not found")
}

func (r *Registry) ListStudents() []Student {
	list := []Student{}
	for _, s := range r.Students {
		list = append(list, s)
	}
	return list
}

func (r *Registry) CoursesCount() map[string]int {
	result := make(map[string]int)
	for _, s := range r.Students {
		for _, c := range s.Courses {
			result[c]++
		}
	}
	return result
}
