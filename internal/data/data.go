// Package data guarda os dados curados do jogo, embutidos no binário.
package data

import "embed"

//go:embed *.json
var files embed.FS

// Read devolve o conteúdo de um arquivo de dados embutido.
func Read(name string) ([]byte, error) { return files.ReadFile(name) }
