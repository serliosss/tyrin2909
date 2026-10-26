package main

import (
	"fmt"
	"net/http"
)

var bookmarks = map[string]string{}

func index(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "<h1>Закладки</h1>")

	if len(bookmarks) == 0 {
		fmt.Fprintln(w, "<h3>Список закладок пуст!</h3>")
	} else {
		fmt.Fprintln(w, "<ul>")
		for name, url := range bookmarks {
			fmt.Fprintf(w, "<li>%s: %s<a href='/delete?name=%s'>Удалить</a></li>", name, url, name)
		}
		fmt.Fprintln(w, "</ul>")
	}

	fmt.Fprintln(w, "<h3>Добавить закладку</h3>")
	fmt.Fprintln(w, `
		<form action="/add" method="post">
		Название: <input name="name"><br>
		Адрес: <input name="url"><br>
		<button type="submit">Добавить</button>
		</form>
	`)
}

func add(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		name := r.FormValue("name")
		url := r.FormValue("url")

		if name != "" && url != "" {
			bookmarks[name] = url	
		}
	}
	
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func deleteBookmarks(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	delete(bookmarks, name)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func main() {
	http.HandleFunc("/", index)
	http.HandleFunc("/add", add)
	http.HandleFunc("/delete", deleteBookmarks)
	fmt.Println("Server is listening...")
	http.ListenAndServe(":8080", nil)
}