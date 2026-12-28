package utils

import (
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// tamanhos pedidos -> tamanho que deve ser usado (CFG-073)
var pageSizeCases = []struct{ in, want int }{
	{-1, 10}, {0, 10}, {1, 1}, {20, 20}, {100, 100}, {101, 100}, {1000, 100},
}

func TestPaginationFromFilter_LimitaOTamanho(t *testing.T) {
	for _, c := range pageSizeCases {
		if got := PaginationFromFilter(nil, &c.in, "", nil, "id").Limit; got != c.want {
			t.Errorf("page_size=%d: limit = %d, esperado %d", c.in, got, c.want)
		}
	}
}

func TestGetPaginationParams_LimitaOTamanho(t *testing.T) {
	for _, c := range pageSizeCases {
		ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
		ctx.Request = httptest.NewRequest("GET", "/?limit="+strconv.Itoa(c.in), nil)
		if got := GetPaginationParams(ctx).Limit; got != c.want {
			t.Errorf("limit=%d: limit = %d, esperado %d", c.in, got, c.want)
		}
	}
}

// Pagination montada à mão também respeita o teto, e o total de páginas usa o tamanho ajustado.
func TestPaginate_LimitaPaginacaoMontadaAMao(t *testing.T) {
	const totalRows = 250
	for _, c := range pageSizeCases {
		db := dryRunDB(t)
		// Sem banco: faz o Count "encontrar" totalRows registros.
		err := db.Callback().Query().After("gorm:query").Register("test:count", func(tx *gorm.DB) {
			if total, ok := tx.Statement.Dest.(*int64); ok {
				*total = totalRows
				tx.RowsAffected = 1 // senão o Count troca o total por RowsAffected
			}
		})
		if err != nil {
			t.Fatal(err)
		}

		pagination := &Pagination{Page: 1, Limit: c.in}
		query, err := Paginate(&orderTestItem{}, pagination, db.Model(&orderTestItem{}))
		if err != nil {
			t.Fatal(err)
		}
		wantPages := (totalRows + c.want - 1) / c.want
		if pagination.Limit != c.want || pagination.TotalPages != wantPages {
			t.Errorf("limit=%d: ficou %d com %d páginas, esperado %d com %d",
				c.in, pagination.Limit, pagination.TotalPages, c.want, wantPages)
		}
		if limit := query.Statement.Clauses["LIMIT"].Expression; limit == nil {
			t.Errorf("limit=%d: consulta sem LIMIT", c.in)
		}
		if response := ApiPaginationFromModel(pagination); response.Limit != c.want {
			t.Errorf("limit=%d: resposta informa %d", c.in, response.Limit)
		}
	}
}
