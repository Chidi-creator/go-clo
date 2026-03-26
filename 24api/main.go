package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"slices"
	"strconv"

	"github.com/gorilla/mux"
)

//Model for course - file

type Course struct {
	CourseId    string  `json:"courseid"`
	CourseName  string  `json:"coursename"`
	CoursePrice int     `json:"price"`
	Author      *Author `json:"author"`
}

type Author struct {
	Fullname string `json:"fullname"`
	Website  string `json:"website"`
}

// fake database
var courses []Course

// middleware, helper -file
func (c *Course) isEmpty() bool {
	// return c.CourseId == "" && c.CourseName == ""
	return c.CourseName == ""

}

func main() {
	fmt.Println("Starting go server")

	r := mux.NewRouter()

	//seeding
	courses = append(courses, Course{CourseId: "2", CourseName: "ReactJs", CoursePrice: 299, Author: &Author{Fullname: "chidi mahnoo", Website: "ico.dev"}})
	courses = append(courses, Course{CourseId: "4", CourseName: "MERN stack", CoursePrice: 199, Author: &Author{Fullname: "Hitesh cloudinary", Website: "go.dev"}})

	//routing
	r.HandleFunc("/", serveHome).Methods("GET")
	r.HandleFunc("/courses", getAllCourses).Methods("GET")
	r.HandleFunc("/course/{id}", getOneCourse).Methods("GET")
	r.HandleFunc("/course", createOneCourse).Methods("POST")
	r.HandleFunc("/course/{id}", updateOneCourse).Methods("PUT")
	r.HandleFunc("/course/{id}", deleteOneCourse).Methods("DELETE")

	//listen for port
	log.Fatal(http.ListenAndServe(":4000", r))
}

func serveHome(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("<h1>Building API with Golang</h1>"))
}

func getAllCourses(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get all courses")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(courses)

}

func getOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get one course")
	w.Header().Set("Content-Type", "application/json")

	//grab request from req parameters

	params := mux.Vars(r)

	//loop through courses and find single course

	for _, course := range courses {
		if course.CourseId == params["id"] {
			json.NewEncoder(w).Encode(course)
			return
		}
	}
	json.NewEncoder(w).Encode("No courses found with given id")

}

func createOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Ceate one course")
	w.Header().Set("Content-Type", "application/json")

	if r.Body == nil {
		json.NewEncoder(w).Encode("Please send some data")
	}

	var course Course
	_ = json.NewDecoder(r.Body).Decode(&course)
	if course.isEmpty() {
		json.NewEncoder(w).Encode("No data inside JSON")
		return
	}

	//generate unique courseid, append into courses
	course.CourseId = strconv.Itoa(rand.Intn(100))
	courses = append(courses, course)
	json.NewEncoder(w).Encode(course)

}

func updateOneCourse(w http.ResponseWriter, r *http.Request) {

	fmt.Println("Update one course")
	w.Header().Set("Content-Type", "application/json")

	//first get the params from req
	params := mux.Vars(r)

	//check if it exists and return
	idx := slices.IndexFunc(courses, func(n Course) bool {
		return n.CourseId == params["id"]
	})

	if idx == -1 {
		json.NewEncoder(w).Encode("Course doesnt exist")
		return
	}

	var updatedCourse Course
	_ = json.NewDecoder(r.Body).Decode(&updatedCourse)

	//keep the same id
	updatedCourse.CourseId = params["id"]

	//overwrite the course at index i
	courses[idx] = updatedCourse

	json.NewEncoder(w).Encode(updatedCourse)

}

func deleteOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Delete one course")
	w.Header().Set("Content-Type", "application/json")

	//first get the params from req
	params := mux.Vars(r)

	//find the course by id

	idx := slices.IndexFunc(courses, func(c Course) bool {
		return c.CourseId == params["id"]
	})

	if idx == -1 {
		json.NewEncoder(w).Encode("Course doesnt exist")
		return
	}

	courses = append(courses[:idx], courses[idx+1:]...)
	json.NewEncoder(w).Encode(courses)

}
