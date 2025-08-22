package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"html"
	"log"
	"net/http"
	"strconv"

	_ "github.com/lib/pq"
)

type Frame struct {
	Id        int64  `json:id`
	Dob       string `json:"dob"`
	Name      string `json:"name"`
	ImagePath string `json:"image_path"`
}

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("/", homepage)
	mux.HandleFunc("/frames", getAllFrames)           //GET выдаем инфу о кадрах в json формате
	mux.HandleFunc("/create", createFrame)            //POST создаем новый кадр ContentType: application/json {"dob":"", "name":"", "image_path"=""}
	mux.HandleFunc("/update", updateFrame)            //PUT обновляем инфу о кадре /update?id=3 ContentType: application/json {"dob":"", "name":"", "image_path"=""}
	mux.HandleFunc("/frames/remove", deleteFrameById) //DELETE удаляем кадр по id /frames/remove?id=3

	log.Print("Server listening on :3000")
	err := http.ListenAndServe(":3000", mux)

	if err != nil {
		fmt.Println("failed to start server")
	}

}

func homepage(w http.ResponseWriter, r *http.Request) {
	//выводим на неизвестный uri
	fmt.Fprintf(w, "Hello %q", html.EscapeString(r.URL.Path))
}

func getAllFrames(w http.ResponseWriter, r *http.Request) {
	//метод GET
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	//подключились к бд
	connStr := "user=postgres password=postgres dbname=photo sslmode=disable" //строка для подключения
	db, err := sql.Open("postgres", connStr)                                  //отрываем коннект с бд
	if err != nil {
		log.Fatal("failed to connnect to db")
	}
	defer db.Close()
	//стянули инфу о кадрах
	rows, err := db.Query("SELECT * FROM photo")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	frames := []Frame{}
	for rows.Next() {
		f := Frame{}
		err := rows.Scan(&f.Id, &f.Dob, &f.Name, &f.ImagePath)
		if err != nil {
			log.Fatal(err)
			continue
		}
		frames = append(frames, f)
	}

	data, err := json.Marshal(frames)
	if err != nil {
		log.Print("can't convert to json data from db")
		return
	}

	fmt.Println(string(data))
	w.Write([]byte(data))
}

func createFrame(w http.ResponseWriter, r *http.Request) {
	//получаем POST запрос с json телом
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	//декодим тело запроса в слайс структур Frame
	var f Frame
	err := json.NewDecoder(r.Body).Decode(&f)
	if err != nil {
		http.Error(w, "Wrong json data in request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	fmt.Println(f.Dob, f.Name, f.ImagePath)

	//заносим эти структуры в бд
	connInfo := "user=postgres password=postgres dbname=photo sslmode=disable"
	db, err := sql.Open("postgres", connInfo)
	if err != nil {
		log.Print("can't connect to db")
		return
	}

	var id int64
	db.QueryRow("INSERT INTO photo (dob, name, image_path) VALUES ($1, $2, $3) returning id", f.Dob, f.Name, f.ImagePath).Scan(&id)

	fmt.Printf("insert frame(id=%d) dob=%s name=%s image_path=%s", id, f.Dob, f.Name, f.ImagePath)

	fmt.Fprintf(w, "created frame with id: %d\n", id)

}

func deleteFrameById(w http.ResponseWriter, r *http.Request) {

	//метод DELETE
	if r.Method != http.MethodDelete {
		w.Header().Set("Allow", http.MethodDelete)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		fmt.Fprintf(w, "can't get id of frame")
		return
	}

	conn, err := sql.Open("postgres", "user=postgres password=postgres dbname=photo sslmode=disable")
	if err != nil {
		log.Fatal("failed to connnect to db")
	}
	defer conn.Close()

	_, err = conn.Exec("DELETE FROM photo WHERE id=$1", id)
	if err != nil {
		log.Print("can't remove record from db")
	}

	fmt.Printf("deleted frame(id=%d)", id)

	fmt.Fprintf(w, "deleted frame with id: %d\n", id)

}

func updateFrame(w http.ResponseWriter, r *http.Request) {

	//метод PUT
	if r.Method != http.MethodPut {
		w.Header().Set("Method", http.MethodPut)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, "can't get id from uri", http.StatusBadRequest)
		return
	}

	//декодируем json тело запроса в структуру Frame
	var f Frame
	err = json.NewDecoder(r.Body).Decode(&f)
	if err != nil {
		http.Error(w, "Wrong json data in request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	//пишем в бд
	conninfo := "user=postgres password=postgres dbname=photo sslmode=disable"
	db, err := sql.Open("postgres", conninfo)
	if err != nil {
		http.Error(w, "can't connect to db", http.StatusInternalServerError)
		return
	}

	db.Exec("UPDATE photo SET dob=$1, name=$2, image_path=$3 WHERE id=$4", f.Dob, f.Name, f.ImagePath, id)

	fmt.Printf("update frame(id=%d) dob=%s name=%s image_path=%s", id, f.Dob, f.Name, f.ImagePath)

	fmt.Fprintf(w, "updated frame with id: %d\n", id)
}
