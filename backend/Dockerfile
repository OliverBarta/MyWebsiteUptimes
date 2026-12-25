# Start from an image that has Go
FROM golang:1.27-alpine
# Work in this folder inside the image
WORKDIR /app
# Copy your code in
COPY go.mod *.go ./
# Compile it while building the image
RUN go build -o /checker .
# Run this when the container starts
CMD ["/checker"]