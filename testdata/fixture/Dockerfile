FROM golang:1.25
WORKDIR /app
COPY . .
RUN go build -o /bin/app .
CMD ["/bin/app"]
