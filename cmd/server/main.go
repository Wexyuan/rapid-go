package main

import (
	"context"

	"github.com/Wexyuan/rapid-go/cmd/server/wire"
)

func main() {
	app, cleanup, err := wire.NewWireApp()
	defer cleanup()

	if err != nil {
		panic(err)
	}
	if err = app.Run(context.Background()); err != nil {
		panic(err)
	}
}
