# build
# ----------------------------------------------------------------------------

FROM golang:1.25.8-alpine AS build

ENV SRC_DIR=/tmp/src
ENV APP_DIR=/tmp/dist

WORKDIR ${SRC_DIR}


RUN mkdir -p ${SRC_DIR} ${APP_DIR}

COPY . .

RUN go mod download && \
    go mod verify && \
    go build -v -o ${APP_DIR}/gp ${SRC_DIR}/main.go


# main
# ----------------------------------------------------------------------------

FROM scratch
EXPOSE 4000

COPY --from=build /tmp/dist/gp /
CMD ["/gp", "--base-dir", "/projects"]

