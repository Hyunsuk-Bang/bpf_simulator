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

FROM golang:1.25.3-bookworm AS sim-builder
RUN apt-get update && apt-get install libpcap-dev -y
WORKDIR /app
RUN git clone https://gitlab.com/hbang3/bpf_simulator.git
RUN cd /app/bpf_simulator && go build cmd/api/main.go

FROM debian:bookworm-slim
RUN apt-get update && apt-get install libpcap-dev graphviz -y
WORKDIR /app
COPY --from=caper-builder /app/caper/_build/caper.native /app/caper/caper.byte
COPY --from=sim-builder /app/bpf_simulator/main /app/main
COPY --from=sim-builder /app/bpf_simulator/static /app/static
COPY --from=sim-builder /app/bpf_simulator/ui /app/ui
COPY --from=sim-builder /app/bpf_simulator/pcap_files /app/pcap_files
RUN chmod +x /app/main /app/caper/caper.byte
ENV PORT=8080
CMD ["/app/main"]
