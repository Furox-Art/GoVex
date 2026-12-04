package main

import (
	"log"

	"github.com/newoxanamerym/GoX/examples/hello/gen/hello"
	goxrt "github.com/newoxanamerym/GoX/pkg/runtime"
	"github.com/newoxanamerym/GoX/pkg/server"
)

func main() {
	app := server.New("GoX — Hello World", func(ctx *goxrt.Context) goxrt.Component {
		return hello.NewHelloApp(ctx)
	})

	if err := app.ListenAndServe(":3000"); err != nil {
		log.Fatal(err)
	}
}
