package my_casbin

import "testing"

func TestEnforcer(t *testing.T) {

	sub := "admin"
	obj := "/api/v1/users"
	method := "GET"

	ok, err := enforcer.Enforce(sub, obj, method)
	if err != nil {
		t.Error(err)
	}
	t.Logf("ok %t", ok)

}
