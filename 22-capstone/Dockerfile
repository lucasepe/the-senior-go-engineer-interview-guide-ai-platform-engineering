FROM golang:latest AS build

WORKDIR .
COPY go.mod ./
COPY ./22-capstone ./22-capstone
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" \
    -o /out/capstone ./22-capstone/cmd/server

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/capstone /capstone
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/capstone"]
