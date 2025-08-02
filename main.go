package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type Subject struct {
	ID    int
	Name  string
	Grade int
	Notes string
}

var (
	subjects []Subject
	nextID   = 1
)

var templates = template.Must(template.New("").ParseGlob("templates/*.html"))

type HomePageData struct {
	Title    string
	Subjects []Subject
}

type ViewPageData struct {
	Title   string
	Subject *Subject
	Error   string
}

type StatsPageData struct {
	Title       string
	Count       int
	Average     float64
	Best        *Subject
	Worst       *Subject
	HasSubjects bool
}

type AddPageData struct {
	Title   string
	Error   string
	Success string
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "❌ ПОМИЛКА: Метод не підтримується", http.StatusMethodNotAllowed)
		return
	}

	data := HomePageData{
		Title:    "Моя картотека предметів",
		Subjects: subjects,
	}

	err := templates.ExecuteTemplate(w, "index.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func addHandler(w http.ResponseWriter, r *http.Request) {
	data := AddPageData{Title: "Додати предмет"}

	if r.Method == "GET" {
		templates.ExecuteTemplate(w, "add.html", data)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "❌ ПОМИЛКА: Метод не підтримується", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		data.Error = "❌ ПОМИЛКА: Неможливо обробити форму"
		templates.ExecuteTemplate(w, "add.html", data)
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	gradeStr := r.FormValue("grade")
	notes := strings.TrimSpace(r.FormValue("notes"))

	if name == "" {
		data.Error = "❌ ПОМИЛКА: Назва предмету обов'язкова"
		templates.ExecuteTemplate(w, "add.html", data)
		return
	}

	grade, err := strconv.Atoi(gradeStr)
	if err != nil || grade < 0 || grade > 12 {
		data.Error = "❌ ПОМИЛКА: Оцінка має бути від 0 до 12"
		templates.ExecuteTemplate(w, "add.html", data)
		return
	}

	subject := Subject{
		ID:    nextID,
		Name:  name,
		Grade: grade,
		Notes: notes,
	}
	subjects = append(subjects, subject)
	nextID++

	data.Success = "✅ Предмет додано успішно!"
	templates.ExecuteTemplate(w, "add.html", data)
}

func viewHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "❌ ПОМИЛКА: Метод не підтримується", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	data := ViewPageData{Title: "Перегляд предмету"}

	if idStr == "" {
		data.Error = "❌ ПОМИЛКА: ID параметр обов'язковий"
		templates.ExecuteTemplate(w, "view.html", data)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		data.Error = "❌ ПОМИЛКА: ID має бути числом"
		templates.ExecuteTemplate(w, "view.html", data)
		return
	}

	for _, s := range subjects {
		if s.ID == id {
			data.Subject = &s
			templates.ExecuteTemplate(w, "view.html", data)
			return
		}
	}

	data.Error = "❌ ПОМИЛКА: Предмет з таким ID не знайдено"
	templates.ExecuteTemplate(w, "view.html", data)
}

func statsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "❌ ПОМИЛКА: Метод не підтримується", http.StatusMethodNotAllowed)
		return
	}

	data := StatsPageData{Title: "Статистика навчання"}

	if len(subjects) == 0 {
		data.HasSubjects = false
		templates.ExecuteTemplate(w, "stats.html", data)
		return
	}

	data.HasSubjects = true
	data.Count = len(subjects)

	sum := 0
	best := subjects[0]
	worst := subjects[0]

	for _, s := range subjects {
		sum += s.Grade
		if s.Grade > best.Grade {
			best = s
		}
		if s.Grade < worst.Grade {
			worst = s
		}
	}

	data.Average = float64(sum) / float64(len(subjects))
	data.Best = &best
	data.Worst = &worst

	templates.ExecuteTemplate(w, "stats.html", data)
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/add", addHandler)
	http.HandleFunc("/view", viewHandler)
	http.HandleFunc("/stats", statsHandler)

	fmt.Println("🚀 Сервер запущено на http://localhost:8080")
	fmt.Println("📍 Доступні маршрути:")
	fmt.Println("   • GET / (список предметів)")
	fmt.Println("   • GET /stats (статистика)")
	fmt.Println("   • POST /add (додавання предмету)")
	fmt.Println("   • GET /view?id=1 (перегляд предмету)")
	fmt.Println("⏹️  Для зупинки натисніть Ctrl+C")

	log.Fatal(http.ListenAndServe(":8080", nil))

}
