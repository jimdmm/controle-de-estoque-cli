package main

import (
	"bufio"
	"controle-de-estoque/controller"
	"controle-de-estoque/model"
	"os"
)

func main() {
	estoque := model.NewInventory()
	controller := controller.New(estoque)
	scanner := bufio.NewScanner(os.Stdin)

	controller.CapturarComando(scanner)
}
