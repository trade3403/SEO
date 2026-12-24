package main

import (
 "net/http/httptest"
 "testing"
)
func TestToken(t *testing.T){
 a,e:=token();if e!=nil{t.Fatal(e)}
 b,e:=token();if e!=nil||a==b{t.Fatal("token collision or failure")}
 r:=httptest.NewRequest("GET","/api/v1/me",nil);r.Header.Set("Authorization","Bearer "+a)
 if bearer(r)!=a||len(tokenHash(a))!=32{t.Fatal("invalid token")}
 r.Header.Set("Authorization","Bearer invalid");if bearer(r)!=""{t.Fatal("accepted malformed token")}
}
func TestPolicy(t *testing.T){
 if validCredentials("admin","short")||validCredentials("Admin","long-enough-password")||!validCredentials("admin","long-enough-password"){t.Fatal("credential validation")}
 if projectRole("admin")||!projectRole("viewer")||!projectRole("developer"){t.Fatal("role validation")}
}
