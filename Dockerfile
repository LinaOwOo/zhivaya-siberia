FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -o /zhivaya-siberia .
FROM alpine:3.22
WORKDIR /app
COPY --from=build /zhivaya-siberia ./zhivaya-siberia
COPY static ./static
EXPOSE 8081
CMD ["./zhivaya-siberia"]
