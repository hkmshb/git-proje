default:
  just -l

init-dev:
  lefthook install
  bun install .
  go get ./...

