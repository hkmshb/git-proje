default:
  just -l

init-dev:
  go get ./...

build:
  go build -o ./gp ./main.go

watch-dev:
  air -c .air.toml

watch-templ:
  templ generate --watch --proxy http://localhost:${PORT}

watch:
  just watch-templ &
  just watch-dev

