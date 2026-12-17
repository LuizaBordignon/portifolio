FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY site ./site
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /servidor ./cmd/servidor

# imagem final só com o programa e os arquivos públicos, sem shell e sem root
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /servidor ./servidor
COPY public ./public
EXPOSE 8080
CMD ["./servidor"]
