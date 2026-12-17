<p align="center"><img src="assets/demo.gif" alt="ARA 1356 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1356 logo" width="120"></p>

# ARA 1356 — Guía de Artesanía

**Historias de artesanía contadas como sendero de talleres — planificadas solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1356/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1356 cuenta historias y rutas de artesanía: dadas paradas de talleres con coordenadas, tiempos de visita y puntuación de historia, las ordena por vecino más cercano desde tu punto de partida, suma distancia en línea recta, traslado y visita, y señala los capítulos de historia más profundos.

- Interfaz ocre de sendero de talleres, con línea de tiempo punteada
- Trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demostración determinista sin conexión
- Gráfico de distancia acumulada generado por el propio código

## Interfaz

![ARA 1356](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. (Go, standard library only)

```bash
./bin/ara1356 demo
./bin/ara1356 route exemplo/roteiro.json
./bin/ara1356 grafico assets/grafico.svg
./bin/ara1356 serve   # http://127.0.0.1:13560
make check
```

## Demostración determinista

```text
ARA 1356 — Guía de Artesanía (demostración, 2026-12-17)
1. Oficina do Barro Vivo    ceramics       + 2.2 km  (cum   2.2 km)  45 min  story 88
2. Casa das Rendeiras       lace           + 4.0 km  (cum   6.3 km)  40 min  story 94
3. Bonecas da Praca         dollmaking     + 2.1 km  (cum   8.4 km)  25 min  story 68
4. Tecelagem da Serra       weaving        + 4.6 km  (cum  13.0 km)  45 min  story 85
5. Luteria do Rio           luthiery       + 3.5 km  (cum  16.5 km)  50 min  story 91
6. Atelie da Palha          basketry       + 4.0 km  (cum  20.6 km)  35 min  story 76
7. Pedra-Sabao do Alto      stone carving  + 8.2 km  (cum  28.8 km)  30 min  story 72
7 stops · 28.8 km · 69 min travel + 270 min visits = 5.7 h total
```

## Entrada de ejemplo

Datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión. Ver [`exemplo/`](exemplo/)

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1356","porta":13560}` |
| GET | `/api/demo` | ruta de demostración determinista |
| POST | `/api/route` | planificar `{"start":{...},"speed_kmh":25,"stops":[...]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Corre solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Los datos de tu ruta nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Las distancias son líneas rectas entre coordenadas que proporcionas y el orden es una heurística del vecino más cercano, no rutas viales. No conoce horarios, acceso ni seguridad — verifica en el lugar antes de viajar.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
