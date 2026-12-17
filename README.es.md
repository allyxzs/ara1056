<p align="center"><img src="assets/demo.gif" alt="ARA 1056 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1056 logo" width="120"></p>

# ARA 1056 — Guía de Reciclaje

**«¿Dónde tiro esto?» — destino, preparación y cuidados para artículos cotidianos, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1056/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1056 es un quiosco local de reciclaje. Escribe un artículo — en inglés, portugués o español, con o sin acentos — y responde con uno de cinco destinos (**reciclar**, **punto especial**, **compostar**, **basura común**, **reutilizar / donar**), cómo prepararlo y qué cuidar. Un artículo desconocido recibe una respuesta honesta: revisa la norma local antes de descartarlo.

- Interfaz quiosco oscura en ámbar, centrada en la búsqueda, con atajos de artículos populares y destino destacado
- Catálogo de 25 artículos cotidianos (botella PET, caja de pizza con grasa, pila, aceite de cocina, ropa vieja…) con alias trilingües, preparación y cuidados
- Cinco destinos que filtran el catálogo; revisión de una lista completa de una vez
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código

## Interfaz

![ARA 1056](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. (Go, solo biblioteca estándar)

```bash
./bin/ara1056 demo --lang es
./bin/ara1056 where "caja de pizza" --lang es
./bin/ara1056 check exemplo/items.json --lang es
./bin/ara1056 grafico assets/grafico.svg
./bin/ara1056 serve   # http://127.0.0.1:10560
make check
```

Usa `--lang pt` o `--lang es` en `demo`, `where` y `check` para salida en portugués o español (el inglés es el predeterminado).

## Demo determinista

```text
ARA 1056 — Guía de Reciclaje (demo, 2026-12-17)
- plastic bottle           -> RECICLAR                           Botella de plástico (PET)
- caixa de pizza           -> COMPOSTAR                          Caja de pizza con grasa
- pilha                    -> PUNTO ESPECIAL                     Pila / batería
- banana peel              -> COMPOSTAR                          Cáscara de plátano / restos de fruta
- camiseta                 -> REUTILIZAR / DONAR                 Ropa vieja / camiseta
- aceite de cocina usado   -> PUNTO ESPECIAL                     Aceite de cocina usado
- mystery gadget xyz       -> DESCONOCIDO — REVISA LA NORMA LOCAL Artículo desconocido
7 artículos · 6 conocidos · recycle 1 · special 2 · compost 2 · reuse 1 · unknown 1 · catálogo de 25 artículos. Las normas locales varían: esta guía no sustituye a tu ciudad ni al servicio de recogida.
```

## Ejemplo de entrada

Mira [`exemplo/items.json`](exemplo/items.json): datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión. Los nombres pueden mezclar EN, PT y ES libremente.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1056","porta":10560}` |
| GET | `/api/demo?lang=en\|pt\|es` | resumen de la demo determinista |
| GET | `/api/catalog?lang=en\|pt\|es` | catálogo completo localizado + conteos |
| POST | `/api/check` | clasifica `{"items":[...],"lang":"es"}` |

## Pruebas

```bash
make test
make check   # pruebas + diff byte a byte del gráfico + demo + ejemplo
```

Las pruebas cubren la búsqueda por alias trilingües (exacta, sin acentos ni mayúsculas, por contención), la guía para artículos desconocidos, la completitud del catálogo en los tres idiomas, la API y que los diccionarios de la página comparten el mismo conjunto de claves en EN/PT/ES, con inglés predeterminado.

## Privacidad

Funciona solo en `127.0.0.1:10560`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Esto es **orientación genérica, no un reglamento oficial**. Las normas de reciclaje y descarte varían mucho por ciudad, barrio y edificio: lo aceptado en la recogida común en un lugar puede requerir un punto especial en otro. ARA 1056 **no** sustituye a tu municipio, servicio de recogida ni programa oficial de residuos peligrosos. Para pilas, químicos, medicamentos, electrónicos y cualquier artículo peligroso, sigue siempre la guía oficial local; ante la duda, revisa la norma local antes de descartar.

## Licencia

MIT © 2026 allyxzs. Mira [LICENSE](LICENSE).
