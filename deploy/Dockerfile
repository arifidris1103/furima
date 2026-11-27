# One recipe for every Go binary in the repo. APP is the main package:
#   docker build -f deploy/Dockerfile --build-arg APP=./services/listing -t furima/listing-svc:dev .
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
ARG APP
RUN test -n "$APP" || (echo "set --build-arg APP=./services/<name>" && exit 1)
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app "$APP"

# distroless: no shell, no package manager, runs as a non-root user.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
ENTRYPOINT ["/app"]
