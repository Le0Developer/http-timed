FROM golang:1.27.4 AS build
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /http-timed .

FROM scratch
COPY --from=build /http-timed /http-timed
USER 65532:65532
EXPOSE 3000
ENTRYPOINT ["/http-timed"]
