package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type Course struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Tag         string `json:"tag"`
	Description string `json:"description"`
	Image       string `json:"image"`
	Price       int    `json:"price"`
	Lessons     int    `json:"lessons"`
	Region      string `json:"region"`
}
type Lesson struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Duration string `json:"duration"`
	Text     string `json:"text"`
	Video    string `json:"video"`
}
type Event struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Date   string `json:"date"`
	Place  string `json:"place"`
	Region string `json:"region"`
	Seats  int    `json:"seats"`
	Price  int    `json:"price"`
	Image  string `json:"image"`
}

var courses = []Course{{1, "Сибирская керамика", "Ремесло", "Пройдём путь от комка глины до чаши с северным характером.", "https://images.unsplash.com/photo-1565193566173-7a0ee3dbe261?auto=format&fit=crop&w=1100&q=85", 3900, 6, "Томск"}, {2, "Травы и таёжные сборы", "Природа", "Учимся узнавать растения и собирать бережно — без вреда лесу.", "https://images.unsplash.com/photo-1470252649378-9c29740c9fa8?auto=format&fit=crop&w=1100&q=85", 2900, 5, "Алтай"}, {3, "Узор сибирской вышивки", "Традиция", "В каждом стежке — знак, память и история северных мастериц.", "https://images.unsplash.com/photo-1452860606245-08befc0ff44b?auto=format&fit=crop&w=1100&q=85", 3400, 8, "Красноярск"}}
var lessons = map[int][]Lesson{1: {{1, "Знакомство с глиной", "08:24", "У каждого месторождения свой характер. Начните с мягкого комка и почувствуйте, как он отвечает на движение рук.", "https://www.youtube-nocookie.com/embed/ScMzIvxBSi4"}, {2, "Подготовка массы", "12:10", "Вымесите глину до однородности и уберите воздушные карманы.", "https://www.youtube-nocookie.com/embed/ScMzIvxBSi4"}, {3, "Первая форма", "16:42", "Соберём простую чашу и сохраним естественный след пальцев.", "https://www.youtube-nocookie.com/embed/ScMzIvxBSi4"}}, 2: {{4, "Знакомство с таёжными травами", "09:15", "Наблюдаем, запоминаем и не собираем то, в чём не уверены.", "https://www.youtube-nocookie.com/embed/ScMzIvxBSi4"}}, 3: {{5, "Нить и первый стежок", "11:18", "Подготовим пяльцы и разберёмся в ритме традиционного узора.", "https://www.youtube-nocookie.com/embed/ScMzIvxBSi4"}}}
var events = []Event{{1, "Гончарный круг: первая чашка", "22 июня · 12:00", "Мастерская «Тёплая глина»", "Томск", 6, 1800, "https://images.unsplash.com/photo-1565193566173-7a0ee3dbe261?auto=format&fit=crop&w=900&q=85"}, {2, "Таёжный гербарий", "28 июня · 10:30", "Берег реки Катунь", "Алтай", 9, 1200, "https://images.unsplash.com/photo-1470252649378-9c29740c9fa8?auto=format&fit=crop&w=900&q=85"}, {3, "Вышивка северного узора", "5 июля · 14:00", "Дом ремёсел", "Красноярск", 4, 1500, "https://images.unsplash.com/photo-1452860606245-08befc0ff44b?auto=format&fit=crop&w=900&q=85"}}
var mu sync.Mutex
var completed = map[int]bool{}
var booked = map[int]int{}

func out(w http.ResponseWriter, x any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(x)
}
func main() {
	http.HandleFunc("/api/courses", func(w http.ResponseWriter, r *http.Request) { out(w, courses) })
	http.HandleFunc("/api/courses/", func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		id, _ := strconv.Atoi(parts[2])
		ls := lessons[id]
		out(w, ls)
	})
	http.HandleFunc("/api/progress/complete", func(w http.ResponseWriter, r *http.Request) {
		var x struct {
			ID int `json:"id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&x)
		mu.Lock()
		completed[x.ID] = true
		mu.Unlock()
		out(w, map[string]bool{"ok": true})
	})
	http.HandleFunc("/api/progress", func(w http.ResponseWriter, r *http.Request) { mu.Lock(); defer mu.Unlock(); out(w, completed) })
	http.HandleFunc("/api/events", func(w http.ResponseWriter, r *http.Request) {
		region := r.URL.Query().Get("region")
		a := []Event{}
		for _, e := range events {
			if region == "" || region == "Все" || e.Region == region {
				e.Seats -= booked[e.ID]
				a = append(a, e)
			}
		}
		out(w, a)
	})
	http.HandleFunc("/api/events/", func(w http.ResponseWriter, r *http.Request) {
		var id int
		_, _ = fmtSscanf(strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/events/"), "/book"), "%d", &id)
		mu.Lock()
		defer mu.Unlock()
		for i := range events {
			if events[i].ID == id {
				if events[i].Seats-booked[id] <= 0 {
					http.Error(w, "Мест нет", 409)
					return
				}
				booked[id]++
				out(w, map[string]any{"ok": true, "remaining": events[i].Seats - booked[id]})
				return
			}
		}
		http.NotFound(w, r)
	})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "static/index.html") })
	log.Println("Живая Сибирь: http://localhost:8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
func fmtSscanf(s, f string, a ...any) (int, error) { return strconv.Atoi(s) }
