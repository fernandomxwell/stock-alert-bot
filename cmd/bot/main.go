package main

import "github.com/fernandomaxwell/stock-alert-bot/internal/app"

func main() {
	server := app.Bootstrap()
	server.Start()
}
