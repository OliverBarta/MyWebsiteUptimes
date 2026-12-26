FROM golang:1.27-alpine AS build
WORKDIR /app
COPY go.mod go.sum *.go ./
RUN CGO_ENABLED=0 go build -o /checker .

FROM gcr.io/distroless/static
COPY --from=build /checker /checker
CMD ["/checker"]