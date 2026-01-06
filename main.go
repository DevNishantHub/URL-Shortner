package main

import (
	"context"
	"html/template"
	"log"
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

