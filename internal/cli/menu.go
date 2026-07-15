package cli

import "fmt"

func ShowMenu() {
	fmt.Print(`
	============ CONTROLE DE ESTOQUE  ==============
	ESCOLHA UMA DAS OPÇÕES:
	1 / adicionar - Adiciona o produto no estoque
	2 / listar    - Lista todos os produtos do estoque
	3 / atualizar - Atualiza um produto do estoque
	4 / deletar   - Deleta um produto do estoque
	0 / sair      - Sair do programa
	=================================================
	Opção: `)
}
