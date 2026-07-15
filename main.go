package main

import (
	"controle-de-estoque/controller"
	"controle-de-estoque/model"
)

func main() {
	estoque := model.NewInventory()
	controller := controller.New(estoque)
	controller.Execute()
}
