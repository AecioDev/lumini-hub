package main

import (
	"os"
	"os/exec"
	"testing"
)

// O run_services.bat compila cada serviço SÓ pelo main.go (`go build main.go`, a mesma regra do
// `go run main.go`). Código movido para outro arquivo do pacote passa em `go build .` e nos demais
// testes, mas quebra essa compilação com "undefined". Este teste compila do mesmo jeito.
func TestMainCompilaSozinho(t *testing.T) {
	out, err := exec.Command("go", "build", "-o", os.DevNull, "main.go").CombinedOutput()
	if err != nil {
		t.Fatalf("o run_services.bat compila só o main.go, e essa compilação falhou: %v\n%s\n"+
			"Mantenha tudo que o main.go usa dentro dele (ou em pacotes importados), não em outro arquivo do package main.", err, out)
	}
}
