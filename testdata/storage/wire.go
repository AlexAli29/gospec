//go:build wireinject

package main

import "github.com/google/wire"

func buildController() *Controller {
	wire.Build(newController)
	return nil
}
