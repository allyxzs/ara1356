<p align="center"><img src="assets/demo.gif" alt="ARA 1356 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1356 logo" width="120"></p>

# ARA 1356 — Guia de Artesanato

**Histórias de artesanato contadas como trilha de oficinas — planejadas só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1356/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1356 conta histórias e roteiros de artesanato: dadas paradas de oficinas com coordenadas, tempos de visita e pontuação de história, ele as ordena pelo vizinho mais próximo a partir do seu ponto de partida, soma distância em linha reta, deslocamento e visita, e sinaliza os capítulos de história mais profundos.

- Interface ocre de trilha de oficinas, com linha do tempo tracejada
- Trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demonstração determinística offline
- Gráfico de distância acumulada gerado pelo próprio código

## Interface

![ARA 1356](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. (Go, standard library only)

```bash
./bin/ara1356 demo
./bin/ara1356 route exemplo/roteiro.json
./bin/ara1356 grafico assets/grafico.svg
./bin/ara1356 serve   # http://127.0.0.1:13560
make check
```

## Demonstração determinística

```text
ARA 1356 — Guia de Artesanato (demonstração, 2026-12-17)
1. Oficina do Barro Vivo    ceramics       + 2.2 km  (cum   2.2 km)  45 min  story 88
2. Casa das Rendeiras       lace           + 4.0 km  (cum   6.3 km)  40 min  story 94
3. Bonecas da Praca         dollmaking     + 2.1 km  (cum   8.4 km)  25 min  story 68
4. Tecelagem da Serra       weaving        + 4.6 km  (cum  13.0 km)  45 min  story 85
5. Luteria do Rio           luthiery       + 3.5 km  (cum  16.5 km)  50 min  story 91
6. Atelie da Palha          basketry       + 4.0 km  (cum  20.6 km)  35 min  story 76
7. Pedra-Sabao do Alto      stone carving  + 8.2 km  (cum  28.8 km)  30 min  story 72
7 stops · 28.8 km · 69 min travel + 270 min visits = 5.7 h total
```

## Entrada de exemplo

Dados fictícios e fixos (data de referência 2026-12-17), totalmente offline. Veja [`exemplo/`](exemplo/)

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1356","porta":13560}` |
| GET | `/api/demo` | roteiro de demonstração determinístico |
| POST | `/api/route` | planejar `{"start":{...},"speed_kmh":25,"stops":[...]}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Os dados do roteiro nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

As distâncias são linhas retas entre coordenadas que você fornece e a ordem é uma heurística do vizinho mais próximo, não roteamento viário. Ele não conhece horários, acesso nem segurança — confira no local antes de viajar.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
