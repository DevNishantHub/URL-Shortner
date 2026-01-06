package main

import (
	"context"
	"fmt"
	"html/template"
	"math/rand"
	"net/http"
	"time"

	"github.com/go-redis/redis/v8"
)

var (
	ctx = context.Background()
	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	homeTemplate = template.Must(template.New("home").Parse(`
		<h2>URL Shortener</h2>
		<form method="post">
			<input type="text" name="long_url" placeholder="Enter long URL" required>
			<button type="submit">Shorten</button>
		</form>
	`))

	resultTemplate = template.Must(template.New("result").Parse(`
		<h2>Shortened URL</h2>
		<p>
			<a href="/{{.}}">
				http://localhost:8080/{{.}}
			</a>
		</p>
	`))
)

func main(){
	mux := http.NewServeMux()
	mux.HandleFunc("/",mainHandler)

	http.ListenAndServe(":8080", mux)
}

func mainHandler(w http.ResponseWriter,r *http.Request){
	if r.URL.Path == "/" {
		homeHandler(w,r)
		return
	}
	redirectHandler(w,r)
}


func homeHandler(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if r.Method == http.MethodPost {
		longUrl := r.FormValue("long_url")
		shortUrl := randomPattern(8)
		err := rdb.Set(ctx,shortUrl,longUrl,0).Err()
		if err != nil {
			fmt.Printf("failed to store in Db %s",&err)
		}
		resultTemplate.Execute(w,shortUrl)
		return
	}
	homeTemplate.Execute(w,nil)
}

func redirectHandler(w http.ResponseWriter,r *http.Request){
	shortKey := r.URL.Path[1:]
	longUrli,err := rdb.Get(ctx,shortKey).Result()
	if err == redis.Nil {
		http.NotFound(w,r)
		return
	}else if err != nil {
		http.Error(w,"server error",http.StatusInternalServerError)
		return
	}
	http.Redirect(w,r,longUrli,http.StatusFound)
}

func randomPattern(length int) string {
	rand.Seed(time.Now().UnixNano())
	b := make([]byte, length+2)
	rand.Read(b)
	return fmt.Sprintf("%x",b)[2:length+2]
}

