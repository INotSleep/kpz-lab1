FROM golang:1.27

WORKDIR /src

COPY app/go.mod app/go.sum ./
RUN go mod download

COPY app/ ./
RUN go build -o /usr/local/bin/kpz-app .

EXPOSE 5179
CMD ["/usr/local/bin/kpz-app"]