#FROM --platform=linux/amd64 ocaml/opam AS BUILDER
FROM ocaml/opam AS builder

RUN apt-get update \
 && apt-get install -y m4
RUN git clone https://gitlab.com/niksu/caper
RUN opam init -y
RUN opam install -y ocamlfind \
 && opam install -y ocamlbuild \
 && opam install -y menhir
RUN cd caper && ./build.sh

#FROM --platform=linux/amd64 golang:1.22
FROM golang:1.22

ENV port 8080
RUN git clone https://gitlab.com/hbang3/bpf_simulator.git
COPY --from=builder /caper/_build/caper.byte /usr/bin/caper
WORKDIR /bpf_simulator

RUN go run cmd/api/main.go