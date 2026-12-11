package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"text/template"
	"time"

	"github.com/mmcdole/gofeed/v2"
)

// Declare type pointer to a template
var tmpl *template.Template

type TmplVars struct {
	FeedItems []gofeed.Item
}

// Using the init function to make sure the template is only parsed once in the program
func init() {
	// template.Must takes the response of template.ParseFiles and does error checking
	tmpl = template.Must(template.ParseFiles("src/readme.tmpl"))
}

func readFeed(ctx context.Context) ([]gofeed.Item, error) {
	feed, err := gofeed.ParseURL(ctx, "https://thegeeklab.de/atom.xml")
	if err != nil {
		return nil, err
	}

	n := min(5, len(feed.Items))
	return feed.Items[:n], nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	items, err := readFeed(ctx)
	if err != nil {
		log.Fatalln(err)
	}

	output, err := os.Create("README.md")
	if err != nil {
		log.Fatalln(err)
	}
	defer func() {
		err := output.Close()
		if err != nil {
			log.Fatalln(err)
		}
	}()

	vars := TmplVars{
		FeedItems: items,
	}

	err = tmpl.Execute(output, vars)
	if err != nil {
		log.Fatalln(err)
	}
}
