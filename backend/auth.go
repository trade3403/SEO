package main

import (
 "context"
 "crypto/rand"
 "crypto/sha256"
 "database/sql"
 _ "embed"
 "encoding/base64"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "regexp"
 "strings"
 "time"

 "golang.org/x/crypto/bcrypt"
)

//go:embed migrations/001_auth.sql
var authSchema string
var usernamePattern=regexp.MustCompile(`^[a-z0-9_][a-z0-9_.-]{2,63}$`)
var projectPattern=regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
const sessionTTL=8*time.Hour

type authService struct{db *sql.DB; dummy []byte; kdfSlots chan struct{}}
type identity struct{ID int64 `json:"id"`; Username string `json:"username"`; Role string `json:"role"`}
type credentials struct{Username string `json:"username"`; Password string `json:"password"`}
type membership struct{UserID int64 `json:"user_id"`; Project string `json:"project"`; Role string `json:"role"`}

func migrate(ctx context.Context,db *sql.DB)error{
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if _,e=tx.ExecContext(ctx,"SELECT pg_advisory_xact_lock(76142002)");e!=nil{return e}
 if _,e=tx.ExecContext(ctx,authSchema);e!=nil{return e}
 return tx.Commit()
}
func newAuth(db *sql.DB)(*authService,error){
 dummy,e:=bcrypt.GenerateFromPassword([]byte("non-account-placeholder"),12);if e!=nil{return nil,e}
 return &authService{db:db,dummy:dummy,kdfSlots:make(chan struct{},2)},nil
}
func validCredentials(u,p string)bool{return usernamePattern.MatchString(u)&&len(p)>=12&&len(p)<=72}
func (a *authService) initAdmin(ctx context.Context,u,p string)error{
 if !validCredentials(u,p){return errors.New("username format or password length invalid (12-72 bytes)")}
 h,e:=bcrypt.GenerateFromPassword([]byte(p),12);if e!=nil{return e}
 tx,e:=a.db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if _,e=tx.ExecContext(ctx,"SELECT pg_advisory_xact_lock(76142003)");e!=nil{return e}
 var exists bool
 if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM users)").Scan(&exists);e!=nil{return e}
 if exists{return errors.New("administrator already initialized")}
 var id int64
 if e=tx.QueryRowContext(ctx,"INSERT INTO users(username,password_hash,role) VALUES($1,$2,'admin') RETURNING id",u,string(h)).Scan(&id);e!=nil{return e}
 if _,e=tx.ExecContext(ctx,"INSERT INTO auth_audit(actor_id,action,target) VALUES($1,'init_admin',$2)",id,u);e!=nil{return e}
 return tx.Commit()
}
func fail(w http.ResponseWriter,n int,msg string){respond(w,n,map[string]string{"error":msg})}
func decode(w http.ResponseWriter,r *http.Request,out any)bool{
 if !strings.HasPrefix(r.Header.Get("Content-Type"),"application/json"){fail(w,415,"json required");return false}
 r.Body=http.MaxBytesReader(w,r.Body,4096)
 d:=json.NewDecoder(r.Body);d.DisallowUnknownFields()
 if d.Decode(out)!=nil || d.Decode(new(any))!=io.EOF{fail(w,400,"invalid request");return false}
 return true
}
func token() (string,error){b:=make([]byte,32);if _,e:=rand.Read(b);e!=nil{return "",e};return base64.RawURLEncoding.EncodeToString(b),nil}
func tokenHash(s string)[]byte{h:=sha256.Sum256([]byte(s));return h[:]}
func bearer(r *http.Request)string{
 s,ok:=strings.CutPrefix(r.Header.Get("Authorization"),"Bearer ");if !ok{return ""}
 b,e:=base64.RawURLEncoding.DecodeString(s);if e!=nil||len(b)!=32{return ""};return s
}
func (a *authService) authenticate(w http.ResponseWriter,r *http.Request)(identity,bool){
 var u identity
 s:=bearer(r);if s==""{fail(w,401,"authentication required");return u,false}
 e:=a.db.QueryRowContext(r.Context(),`SELECT u.id,u.username,u.role FROM auth_sessions s JOIN users u ON u.id=s.user_id WHERE s.token_hash=$1 AND s.expires_at>now() AND u.enabled`,tokenHash(s)).Scan(&u.ID,&u.Username,&u.Role)
 if errors.Is(e,sql.ErrNoRows){fail(w,401,"authentication required");return u,false}
 if e!=nil{fail(w,503,"authentication unavailable");return u,false}
 return u,true
}
func (a *authService) admin(w http.ResponseWriter,r *http.Request)(identity,bool){
 u,ok:=a.authenticate(w,r);if !ok{return u,false}
 if u.Role!="admin"{fail(w,403,"forbidden");return u,false};return u,true
}
func (a *authService) acquire(w http.ResponseWriter)bool{
 select{case a.kdfSlots<-struct{}{}:return true;default:fail(w,429,"try again later");return false}
}
func (a *authService) release(){<-a.kdfSlots}
func (a *authService) login(w http.ResponseWriter,r *http.Request){
 var c credentials
 if !decode(w,r,&c){return}
 if !validCredentials(c.Username,c.Password){fail(w,401,"invalid credentials");return}
 if !a.acquire(w){return};defer a.release()
 ctx:=r.Context()
 // Serialize and limit attempts per existing or unknown username; prune old records.
 if _,e:=a.db.ExecContext(ctx,"DELETE FROM auth_login_limits WHERE window_start<now()-interval '1 day'");e!=nil{fail(w,503,"authentication unavailable");return}
 var attempts int
 e:=a.db.QueryRowContext(ctx,`INSERT INTO auth_login_limits(username,window_start,attempts) VALUES($1,now(),1)
 ON CONFLICT(username) DO UPDATE SET attempts=CASE WHEN auth_login_limits.window_start<now()-interval '15 minutes' THEN 1 ELSE LEAST(auth_login_limits.attempts+1,100) END,
 window_start=CASE WHEN auth_login_limits.window_start<now()-interval '15 minutes' THEN now() ELSE auth_login_limits.window_start END RETURNING attempts`,c.Username).Scan(&attempts)
 if e!=nil{fail(w,503,"authentication unavailable");return}
 if attempts>8{fail(w,429,"try again later");return}
 var u identity;var hash string;var enabled bool
 e=a.db.QueryRowContext(ctx,"SELECT id,username,role,password_hash,enabled FROM users WHERE username=$1",c.Username).Scan(&u.ID,&u.Username,&u.Role,&hash,&enabled)
 if e!=nil && !errors.Is(e,sql.ErrNoRows){fail(w,503,"authentication unavailable");return}
 if errors.Is(e,sql.ErrNoRows){hash=string(a.dummy)}
 match:=bcrypt.CompareHashAndPassword([]byte(hash),[]byte(c.Password))==nil
 if !match||!enabled||u.ID==0{fail(w,401,"invalid credentials");return}
 raw,e:=token();if e!=nil{fail(w,503,"authentication unavailable");return}
 tx,e:=a.db.BeginTx(ctx,nil);if e!=nil{fail(w,503,"authentication unavailable");return};defer tx.Rollback()
 expiry:=time.Now().UTC().Add(sessionTTL)
 if _,e=tx.ExecContext(ctx,"DELETE FROM auth_sessions WHERE expires_at<=now()");e!=nil{fail(w,503,"authentication unavailable");return}
 if _,e=tx.ExecContext(ctx,"INSERT INTO auth_sessions(token_hash,user_id,expires_at) VALUES($1,$2,$3)",tokenHash(raw),u.ID,expiry);e!=nil{fail(w,503,"authentication unavailable");return}
 if _,e=tx.ExecContext(ctx,"DELETE FROM auth_login_limits WHERE username=$1",c.Username);e!=nil{fail(w,503,"authentication unavailable");return}
 if _,e=tx.ExecContext(ctx,"INSERT INTO auth_audit(actor_id,action,target) VALUES($1,'login',$2)",u.ID,u.Username);e!=nil||tx.Commit()!=nil{fail(w,503,"authentication unavailable");return}
 respond(w,200,map[string]any{"access_token":raw,"token_type":"Bearer","expires_at":expiry,"user":u})
}
func (a *authService) logout(w http.ResponseWriter,r *http.Request){
 u,ok:=a.authenticate(w,r);if !ok{return}
 tx,e:=a.db.BeginTx(r.Context(),nil);if e!=nil{fail(w,503,"logout unavailable");return};defer tx.Rollback()
 if _,e=tx.ExecContext(r.Context(),"DELETE FROM auth_sessions WHERE token_hash=$1",tokenHash(bearer(r)));e!=nil{fail(w,503,"logout unavailable");return}
 if _,e=tx.ExecContext(r.Context(),"INSERT INTO auth_audit(actor_id,action,target) VALUES($1,'logout',$2)",u.ID,u.Username);e!=nil||tx.Commit()!=nil{fail(w,503,"logout unavailable");return}
 respond(w,200,map[string]string{"status":"ok"})
}
func (a *authService) createUser(w http.ResponseWriter,r *http.Request){
 actor,ok:=a.admin(w,r);if !ok{return}
 var c credentials;if !decode(w,r,&c){return}
 if !validCredentials(c.Username,c.Password){fail(w,400,"invalid username or password (12-72 bytes)");return}
 if !a.acquire(w){return};defer a.release()
 hash,e:=bcrypt.GenerateFromPassword([]byte(c.Password),12);if e!=nil{fail(w,503,"unavailable");return}
 tx,e:=a.db.BeginTx(r.Context(),nil);if e!=nil{fail(w,503,"unavailable");return};defer tx.Rollback()
 var id int64
 e=tx.QueryRowContext(r.Context(),"INSERT INTO users(username,password_hash,role) VALUES($1,$2,'member') ON CONFLICT(username) DO NOTHING RETURNING id",c.Username,string(hash)).Scan(&id)
 if errors.Is(e,sql.ErrNoRows){fail(w,409,"username exists");return};if e!=nil{fail(w,503,"unavailable");return}
 if _,e=tx.ExecContext(r.Context(),"INSERT INTO auth_audit(actor_id,action,target) VALUES($1,'create_user',$2)",actor.ID,c.Username);e!=nil||tx.Commit()!=nil{fail(w,503,"unavailable");return}
 respond(w,201,identity{id,c.Username,"member"})
}
func projectRole(r string)bool{return r=="viewer"||r=="operator"||r=="developer"}
func (a *authService) grant(w http.ResponseWriter,r *http.Request){
 actor,ok:=a.admin(w,r);if !ok{return}
 var m membership;if !decode(w,r,&m){return}
 if m.UserID<=0||!projectPattern.MatchString(m.Project)||!projectRole(m.Role){fail(w,400,"invalid membership");return}
 tx,e:=a.db.BeginTx(r.Context(),nil);if e!=nil{fail(w,503,"unavailable");return};defer tx.Rollback()
 var exists bool
 if e=tx.QueryRowContext(r.Context(),"SELECT EXISTS(SELECT 1 FROM users WHERE id=$1 AND enabled AND role='member')",m.UserID).Scan(&exists);e!=nil{fail(w,503,"unavailable");return}
 if !exists{fail(w,404,"member not found");return}
 if _,e=tx.ExecContext(r.Context(),"INSERT INTO project_memberships(project_key,user_id,role) VALUES($1,$2,$3) ON CONFLICT(project_key,user_id) DO UPDATE SET role=EXCLUDED.role",m.Project,m.UserID,m.Role);e!=nil{fail(w,503,"unavailable");return}
 if _,e=tx.ExecContext(r.Context(),"INSERT INTO auth_audit(actor_id,action,target) VALUES($1,'grant_project',$2)",actor.ID,fmt.Sprintf("%s:%d:%s",m.Project,m.UserID,m.Role));e!=nil||tx.Commit()!=nil{fail(w,503,"unavailable");return}
 respond(w,200,m)
}
func (a *authService) access(w http.ResponseWriter,r *http.Request){
 u,ok:=a.authenticate(w,r);if !ok{return}
 p:=r.PathValue("project");if !projectPattern.MatchString(p){fail(w,400,"invalid project");return}
 role:="admin"
 if u.Role!="admin"{
  e:=a.db.QueryRowContext(r.Context(),"SELECT role FROM project_memberships WHERE project_key=$1 AND user_id=$2",p,u.ID).Scan(&role)
  if errors.Is(e,sql.ErrNoRows){fail(w,403,"forbidden");return};if e!=nil{fail(w,503,"unavailable");return}
 }
 respond(w,200,map[string]string{"project":p,"role":role})
}
func (a *authService) register(m *http.ServeMux){
 m.HandleFunc("POST /api/v1/auth/login",a.login)
 m.HandleFunc("POST /api/v1/auth/logout",a.logout)
 m.HandleFunc("GET /api/v1/me",func(w http.ResponseWriter,r *http.Request){if u,ok:=a.authenticate(w,r);ok{respond(w,200,u)}})
 m.HandleFunc("POST /api/v1/admin/users",a.createUser)
 m.HandleFunc("POST /api/v1/admin/project-memberships",a.grant)
 m.HandleFunc("GET /api/v1/projects/{project}/access",a.access)
}
