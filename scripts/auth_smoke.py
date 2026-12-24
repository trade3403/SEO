"""Integration test against ephemeral Compose, never a production instance."""
import json
import subprocess
import urllib.request
import urllib.error

def compose(*args, stdin=None, check=True):
    return subprocess.run(["docker", "compose", *args], input=stdin, text=True, check=check, capture_output=True)

def req(method, path, data=None, token=None, expected=200):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    body = json.dumps(data).encode() if data is not None else None
    request = urllib.request.Request("http://127.0.0.1:8088/api/v1" + path, body, headers, method=method)
    try:
        with urllib.request.urlopen(request, timeout=20) as res:
            status, result = res.status, json.load(res)
    except urllib.error.HTTPError as err:
        status, result = err.code, json.load(err)
    assert status == expected, (method, path, status, expected)
    return result

def login(username, password, expected=200):
    return req("POST", "/auth/login", {"username": username, "password": password}, expected=expected)

def sql(query):
    return compose("exec", "-T", "db", "psql", "-v", "ON_ERROR_STOP=1", "-U", "seo", "-d", "seo", "-Atc", query).stdout.strip()

pw = "CI-only-admin-password"
member_pw = "CI-only-member-password"
compose("exec", "-T", "api", "seo", "init-admin", "admin", stdin=pw+"\n")
assert compose("exec", "-T", "api", "seo", "init-admin", "second", stdin=pw+"\n", check=False).returncode != 0
req("GET", "/me", expected=401)
login("admin", "wrong-password-long", 401)
admin = login("admin", pw)["access_token"]
assert req("GET", "/me", token=admin)["role"] == "admin"
member = req("POST", "/admin/users", {"username":"member","password":member_pw}, admin, 201)
req("POST", "/admin/users", {"username":"member","password":member_pw}, admin, 409)
mt = login("member", member_pw)["access_token"]
req("POST", "/admin/users", {"username":"evil","password":member_pw}, mt, 403)
req("GET", "/projects/site-a/access", token=mt, expected=403)
req("POST", "/admin/project-memberships", {"user_id":member["id"],"project":"site-a","role":"viewer"}, admin)
assert req("GET", "/projects/site-a/access", token=mt)["role"] == "viewer"
req("GET", "/projects/site-b/access", token=mt, expected=403)
assert sql("SELECT count(*) FROM users WHERE password_hash LIKE '$2%';") == "2"
assert sql("SELECT count(*) FROM auth_sessions WHERE octet_length(token_hash)=32;") == "2"
compose("restart", "api")
compose("up","-d","--wait","--wait-timeout","120")
assert req("GET", "/me", token=mt)["username"]=="member"
req("POST", "/auth/logout", token=mt)
req("GET", "/me", token=mt, expected=401)
sql("UPDATE auth_sessions SET expires_at=now()-interval '1 second';")
req("GET", "/me", token=admin, expected=401)
for _ in range(8):
    login("unknown", "wrong-password-long", 401)
login("unknown", "wrong-password-long", 429)
assert int(sql("SELECT count(*) FROM auth_audit;")) >= 5
print("A02_AUTH_SMOKE_PASS: initialization, login, role isolation, persistence, logout, expiry, rate limit, hashed data and audit")
