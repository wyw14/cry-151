FROM golang:1.26.2
WORKDIR /app
ENV GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local CGO_ENABLED=0
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
RUN go build -mod=vendor -o /usr/local/bin/thrustcell ./cmd/thrustcell
CMD ["/usr/local/bin/thrustcell", "-addr", "0.0.0.0:21251", "-data", "/data", "-web", "/app/web"]
