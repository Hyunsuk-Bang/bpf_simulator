FROM --platform=linux/amd64 ocaml/opam:debian-ocaml-4.08-flambda AS BUILDER
#FROM ocaml/opam:debian-ocaml-4.08-flambda AS builder

RUN sudo apt-get update \
 && sudo apt-get install -y m4 \
 && sudo apt-get install libpcap-dev -y
RUN opam init -y
RUN opam install -y ocamlfind \
 && opam install -y ocamlbuild \
 && opam install -y menhir
RUN git clone https://gitlab.com/hbang3/bpf_simulator.git
RUN cd bpf_simulator
RUN git submodule update --init --recursive
RUN cd caper && ./build.sh

RUN $HOME
RUN wget https://go.dev/dl/go1.22.5.linux-amd64.tar.gz
RUN sudo tar -C /usr/local -xzf go1.22.5.linux-amd64.tar.gz
RUN export PATH=$PATH:/usr/local/go/bin

RUN cd bpf_simulator
ENV PORT 8080
RUN go mod tidy

CMD ["go", "run", "cmd/api/main.go"]
