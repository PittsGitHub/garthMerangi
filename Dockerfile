# ---- build stage ----
FROM golang:1.24.3-alpine AS build
WORKDIR /app

# git is sometimes needed for modules
RUN apk add --no-cache ca-certificates git

# add in go.sum to be copied if external modules are added later
COPY go.mod ./

# uncomment line below if external modules are added and need downloading
RUN go mod download || true

# copy the whole repo
COPY . .

# build the web binary (adjust if your main package path differs)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags="-s -w" \
  -o /out/web ./cmd/web

# ---- runtime stage ----
FROM alpine:3.20
WORKDIR /app
RUN apk add --no-cache ca-certificates && update-ca-certificates

# copy binary + runtime assets
COPY --from=build /out/web /app/web
COPY --from=build /app/public /app/public
COPY --from=build /app/templates /app/templates
# If you have other folders your app reads at runtime, copy them too:
# COPY --from=build /app/assets /app/assets

EXPOSE 8666
ENV PORT=8666

CMD ["/app/web"]
