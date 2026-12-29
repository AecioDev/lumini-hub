package domain

import (
	"testing"
	"time"
)

func TestPendingInvite_NaListaENoDetalhe(t *testing.T) {
	now := time.Now()
	for _, c := range []struct {
		lastLogin *time.Time
		want      bool
	}{{nil, true}, {&now, false}} {
		u := User{LastLogin: c.lastLogin}
		if ApiUserFromModel(u).PendingInvite != c.want || ApiUserDetailFromModel(u).PendingInvite != c.want {
			t.Errorf("pending_invite deveria ser %v", c.want)
		}
	}
}
