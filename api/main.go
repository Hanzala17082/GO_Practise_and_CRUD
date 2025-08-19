package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand" // changed from crypto/rand to math/rand for Seed and Intn
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// Model for courses
type Course struct {
	CourseId    string  `json:"course_id"`
	CourseName  string  `json:"course_name"`
	CoursePrice int     `json:"course_price"`
	Author      *Author `json:"author"`
}

type Author struct {
	Fullname string `json:"fullname"`
	Website  string `json:"website"`
}

// Fake DB
var courses []Course

// Middleware-like helper
func (c *Course) IsEmpty() bool {
	return c.CourseName == ""
}

func main() {
	fmt.Println("API application started")
	r := mux.NewRouter()

	// Seeding data
	courses = append(courses, Course{CourseId: "1", CourseName: "ReactJS Bootcamp", CoursePrice: 299, Author: &Author{Fullname: "hanzala1", Website: "hanzala.com"}})
	courses = append(courses, Course{CourseId: "2", CourseName: "python", CoursePrice: 39, Author: &Author{Fullname: "hanzala2", Website: "hanzala.com"}})
	courses = append(courses, Course{CourseId: "3", CourseName: "JS", CoursePrice: 699, Author: &Author{Fullname: "hanzala3", Website: "hanzala.com"}})
	courses = append(courses, Course{CourseId: "4", CourseName: "Java", CoursePrice: 299, Author: &Author{Fullname: "hanzala4", Website: "hanzala.com"}})

	// Routing
	r.HandleFunc("/", serveHome).Methods("GET")
	r.HandleFunc("/courses", getAllCourse).Methods("GET")
	r.HandleFunc("/course/{courseId}", getOneCourse).Methods("GET")
	r.HandleFunc("/course", createOneCourse).Methods("POST")
	r.HandleFunc("/course/{courseId}", updateOneCourse).Methods("PUT")
	r.HandleFunc("/course/{courseId}", deleteOneCourse).Methods("DELETE")

	log.Fatal(http.ListenAndServe(":4000", r))
}

// Handlers

func serveHome(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("<h1>Welcome to the home page</h1>"))
}

func getAllCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get all courses")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(courses)
}

func getOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get one course")
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	for _, course := range courses {
		if course.CourseId == params["courseId"] {
			json.NewEncoder(w).Encode(course)
			return
		}
	}
	json.NewEncoder(w).Encode("No course found with that ID")
}

func createOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Create one course")
	w.Header().Set("Content-Type", "application/json")

	if r.Body == nil {
		json.NewEncoder(w).Encode("Please send some data")
		return
	}

	var course Course
	_ = json.NewDecoder(r.Body).Decode(&course)

	if course.IsEmpty() {
		json.NewEncoder(w).Encode("No data inside request body")
		return
	}

	// Generate random ID
	rand.Seed(time.Now().UnixNano())
	course.CourseId = strconv.Itoa(rand.Intn(1000000))

	courses = append(courses, course)
	json.NewEncoder(w).Encode(course)
}

func updateOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Update one course")
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)

	for index, course := range courses {
		if course.CourseId == params["courseId"] {
			// Delete the existing course
			courses = append(courses[:index], courses[index+1:]...)

			// Add the updated course
			var updatedCourse Course
			_ = json.NewDecoder(r.Body).Decode(&updatedCourse)
			updatedCourse.CourseId = params["courseId"]

			courses = append(courses, updatedCourse)
			json.NewEncoder(w).Encode(updatedCourse)
			return
		}
	}

	json.NewEncoder(w).Encode("Course not found")
}

func deleteOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Delete one course")
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)

	for index, course := range courses {
		if course.CourseId == params["courseId"] {
			courses = append(courses[:index], courses[index+1:]...)
			json.NewEncoder(w).Encode("Course with ID " + params["courseId"] + " has been deleted successfully")
			return
		}
	}
	json.NewEncoder(w).Encode("Course not found")
}
