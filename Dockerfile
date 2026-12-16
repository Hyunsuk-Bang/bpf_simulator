# --- Caper: the OCaml BPF compiler ---------------------------------------
FROM ocaml/opam:debian-12-ocaml-5.2 AS caper-builder
WORKDIR /app
RUN sudo apt-get update \
 && sudo apt-get install -y m4
RUN opam init -y
RUN opam install -y ocamlfind \
 && opam install -y ocamlbuild \
 && opam install -y menhir
RUN git clone https://gitlab.com/niksu/caper.git
RUN cd caper && ./build.sh caper.native

# --- The Go server -------------------------------------------------------
# Built from the local working tree, not a git clone, so the image contains
# whatever is checked out here.
FROM golang:1.25.3-bookworm AS sim-builder
RUN apt-get update && apt-get install -y libpcap-dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY pkg/ ./pkg/
RUN go build -o /out/main ./cmd/api

# --- Runtime -------------------------------------------------------------
FROM debian:bookworm-slim
RUN apt-get update \
 && apt-get install -y --no-install-recommends libpcap0.8 graphviz \
 && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=caper-builder /app/caper/_build/caper.native /app/caper/caper.byte
COPY --from=sim-builder /out/main /app/main
# Templates and CSS are read from disk at runtime, relative to the workdir.
COPY ui/ /app/ui/
COPY static/ /app/static/
COPY pcap_files/ /app/pcap_files/
RUN chmod +x /app/main /app/caper/caper.byte
ENV PORT=8080
EXPOSE 8080
CMD ["/app/main"]
