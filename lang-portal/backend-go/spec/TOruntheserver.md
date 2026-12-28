## run

Start the Go backend server on port `8080` (uses `words.db` by default):

```bash
cd /home/aman_shankar/GENAI-65hr-/lang-portal/backend-go
go run .
```

## Test code

When running tests, use a test database for the Go app:

```bash
cd /home/aman_shankar/GENAI-65hr-/lang-portal/backend-go
DB_PATH=./test_words.db go run .
```

*(Optionally run on a separate port with `DB_PATH=./test_words.db PORT=8081 go run .`. On startup `main.go` runs migrations only; seed a brand-new test DB via `curl -X POST http://127.0.0.1:8080/api/full_reset`, or let `rspec` do it automatically in `before(:all)`.)*

Running a test:

### RSpec API specs (in a second terminal)

```bash
# Load RVM and select Ruby 4.1.0 (one-time per non-login shell)
source "$HOME/.rvm/scripts/rvm"
rvm use 4.1.0

# Run all specs against the default server (http://127.0.0.1:8080)
cd /home/aman_shankar/GENAI-65hr-/lang-portal/backend-go
rspec

# Or target a single spec file / custom port
API_URL=http://127.0.0.1:8081 rspec spec/api_spec.rb
```

*(If `rspec` is not yet installed in your active Ruby version, run `gem install rspec` once.)*

### Go tests (uses isolated temp databases automatically)

```bash
cd /home/aman_shankar/GENAI-65hr-/lang-portal/backend-go
go test -v ./...
```

### Kill it already running go server.

```bash
lsof -ti:8080 | xargs kill -9
```
# Quickest (kills the process on TCP port 8080)
fuser -k 8080/tcp

# Or see the PID first with ss, then kill it
ss -ltnp | grep :8080
kill <PID>

### Reset / seed the production database for tests

```bash
curl -X POST http://127.0.0.1:8080/api/full_reset
```

### List all running Go processes listening on a port

```bash
lsof -ti:8080
```