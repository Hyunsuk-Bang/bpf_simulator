# --- Caper: the OCaml BPF compiler ---------------------------------------
FROM ocaml/opam:debian-12-ocaml-5.2 AS caper-builder
WORKDIR /app
RUN sudo apt-get update \
 && sudo apt-get install -y m4
RUN opam init -y
RUN opam install -y ocamlfind \
 && opam install -y ocamlbuild \
 && opam install -y menhir
# Pinned to a commit so a new upstream push changes the build only when bumped here.
# Currently niksu/caper!85 (BPF from the AST, header context in disjunctions,
# identical-block merging); switch CAPER_REF to master once it merges.
ARG CAPER_REF=refs/merge-requests/85/head
ARG CAPER_COMMIT=eae87d67609cfc374c7fe75b658a5e9430966a7c
RUN git clone https://gitlab.com/niksu/caper.git \
 && cd caper \
 && git fetch origin "${CAPER_REF}" \
 && git checkout --detach "${CAPER_COMMIT}"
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
