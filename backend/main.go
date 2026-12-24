package main

import (
 "context"
 "database/sql"
 "encoding/json"
 "fmt"
 "io"
 "log"
 "net"
 "net/http"
 "net/url"
 "os"
 "strings"
 "time"

 _ "github.com/lib/pq"
)

func routes(stores ...*authService) http.Handler {
 mux := http.NewServeMux()
 mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
  if len(stores)>0 {
   ctx,cancel:=context.WithTimeout(r.Context(),2*time.Second); defer cancel()
   if stores[0].db.PingContext(ctx)!=nil { respond(w,503,map[string]string{"status":"unavailable"}); return }
  }
  respond(w,200,map[string]string{"status":"ok"})
 })
 if len(stores)>0 { stores[0].register(mux) }
 return mux
}

func openDB() (*sql.DB,error) {
 password:=os.Getenv("POSTGRES_PASSWORD")
 if password=="" { return nil,fmt.Errorf("POSTGRES_PASSWORD required") }
 host:=os.Getenv("POSTGRES_HOST")
 if host=="" { host="db" }
 mode:=os.Getenv("POSTGRES_SSLMODE")
 if mode=="" { mode="verify-full" }
 if mode!="verify-full" && !(mode=="disable" && os.Getenv("SEO_LOCAL_DEV")=="1") {return nil,fmt.Errorf("invalid SSL mode")}
 u:=url.URL{Scheme:"postgres",User:url.UserPassword("seo",password),Host:net.JoinHostPort(host,"5432"),Path:"/seo"}
 q:=u.Query(); q.Set("sslmode",mode); u.RawQuery=q.Encode()
 db,err:=sql.Open("postgres",u.String())
 if err!=nil{return nil,err}
 db.SetMaxOpenConns(10);db.SetMaxIdleConns(5);db.SetConnMaxLifetime(15*time.Minute)
 return db,nil
}
func run() error {
 db,err:=openDB();if err!=nil{return err};defer db.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 if err=db.PingContext(ctx);err!=nil{return fmt.Errorf("database unavailable")}
 if err=migrate(ctx,db);err!=nil{return fmt.Errorf("auth migration failed: %w",err)}
 a,err:=newAuth(db);if err!=nil{return err}
 if len(os.Args)>1 {
  if len(os.Args)!=3 || os.Args[1]!="init-admin" {return fmt.Errorf("usage: seo init-admin USERNAME (password via stdin)")}
  raw,err:=io.ReadAll(io.LimitReader(os.Stdin,256));if err!=nil{return err}
  password:=strings.TrimSuffix(strings.TrimSuffix(string(raw),"\n"),"\r")
  if err=a.initAdmin(ctx,os.Args[2],password);err!=nil{return err}
  fmt.Println("administrator initialized")
  return nil
 }
 s:=&http.Server{Addr:":8080",Handler:routes(a),ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,WriteTimeout:15*time.Second,IdleTimeout:60*time.Second,MaxHeaderBytes:16<<10}
 return s.ListenAndServe()
}
func main(){if err:=run();err!=nil{log.Fatal(err)}}

func respond(w http.ResponseWriter,status int,value any){
 w.Header().Set("Content-Type","application/json")
 w.Header().Set("Cache-Control","no-store")
 w.Header().Set("X-Content-Type-Options","nosniff")
 w.WriteHeader(status)
 _=json.NewEncoder(w).Encode(value)
}
