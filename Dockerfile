FROM golang:1.27.1-bookworm
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o /app/todo-api ./todoList

CMD ["/app/todo-api"]