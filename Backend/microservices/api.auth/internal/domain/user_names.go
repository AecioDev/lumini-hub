package domain

import (
	"errors"
	"strconv"
	"strings"
)

// MaxUserNameIDs é o máximo de IDs distintos por consulta de nomes (GET /users/names).
const MaxUserNameIDs = 100

var errUserNameIDs = errors.New("ids: informe de 1 a 100 números inteiros positivos, separados por vírgula")

// ApiUserName é o mínimo para a tela mostrar quem fez algo. Não acrescente dado aqui: a rota que o
// devolve só exige estar logado.
type ApiUserName struct {
	ID      uint   `json:"id"`
	Name    string `json:"name"`
	Deleted bool   `json:"deleted"`
}

// UserNameRecord é o que o repository lê para montar o ApiUserName.
type UserNameRecord struct {
	ID          uint
	Name        string
	Deleted     bool
	IsDeveloper bool
}

// ParseUserNameIDs lê o parâmetro ids ("3,5"): de 1 a MaxUserNameIDs inteiros positivos; repetidos
// contam uma vez.
func ParseUserNameIDs(raw string) ([]uint, error) {
	var ids []uint
	seen := map[uint]bool{}
	for _, part := range strings.Split(raw, ",") {
		// 63 bits: o maior número que a coluna (bigint) aceita.
		value, err := strconv.ParseUint(part, 10, 63)
		if err != nil || value == 0 {
			return nil, errUserNameIDs
		}
		id := uint(value)
		if seen[id] {
			continue
		}
		if len(ids) == MaxUserNameIDs {
			return nil, errUserNameIDs
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return ids, nil
}
