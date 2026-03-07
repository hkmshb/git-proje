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

docker-build:
  docker buildx build -t hkmshb/gp:0.1.0 .

docker-run:
  docker run --rm \
    -p 4000:4000 \
    -v ${HOME}/projects/hazel:/projects \
    hkmshb/gp:0.1.0

