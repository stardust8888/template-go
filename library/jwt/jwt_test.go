package jwt

import (
	"fmt"
	"testing"

	"template-go/library/security"
	"template-go/utils/constant"
	"template-go/utils/x/timex"
)

func TestJWT(t *testing.T) {
	err := security.Init()
	if err != nil {
		fmt.Println(err)
		return
	}
	key, err := security.DeriveKey(security.PurposeKMSAdminLogin)
	if err != nil {
		fmt.Println(err)
		return
	}
	jt, err := New(key, timex.Week)
	if err != nil {
		fmt.Println(err)
		return
	}

	t.Run("print token", func(t *testing.T) {
		simple1 := constant.SimpleAdmin{ID: 1}
		token1, err := jt.GenerateToken(simple1)
		if err != nil {
			fmt.Println(err)
			return
		}
		simple2 := constant.SimpleAdmin{ID: 2}
		token2, err := jt.GenerateToken(simple2)
		if err != nil {
			fmt.Println(err)
			return
		}
		simple3 := constant.SimpleAdmin{ID: 3}
		token3, err := jt.GenerateToken(simple3)
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Println(token1)
		fmt.Println(token2)
		fmt.Println(token3)
	})

}

func TestJWT_ParseToken(t *testing.T) {
	err := security.Init()
	if err != nil {
		fmt.Println(err)
		return
	}
	key, err := security.DeriveKey(security.PurposeKMSAdminLogin)
	if err != nil {
		fmt.Println(err)
		return
	}
	jt, err := New(key, timex.Week)
	if err != nil {
		fmt.Println(err)
		return
	}
	claim, err := jt.ParseToken("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VySUQiOjEsInd4T3BlbklEIjoiIiwiaXNBZG1pbiI6MCwiZXhwIjoxNzk2OTU0MjYxLCJuYmYiOjE3OTYzNDk0NjEsImlhdCI6MTc5NjM0OTQ2MX0.k2Fkzg_neaG7E7J_F5ZrAfZXCmh_Vykm2f3JYQybttU")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(claim)
}
