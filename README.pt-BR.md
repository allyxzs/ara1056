<p align="center"><img src="assets/demo.gif" alt="ARA 1056 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1056 logo" width="120"></p>

# ARA 1056 — Guia de Reciclagem

**“Onde descarto isto?” — destino, preparo e cuidados para itens do dia a dia, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1056/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1056 é um quiosque local de reciclagem. Digite um item — em inglês, português ou espanhol, com ou sem acento — e ele responde com um de cinco destinos (**reciclar**, **coleta especial**, **compostar**, **lixo comum**, **reutilizar / doar**), como preparar o item e com o que ter cuidado. Item desconhecido recebe resposta honesta: confira a regra local antes de descartar.

- Interface quiosque escura em âmbar, centrada na busca, com atalhos de itens populares e destino em destaque
- Catálogo de 25 itens do dia a dia (garrafa PET, caixa de pizza engordurada, pilha, óleo de cozinha, roupa velha…) com aliases trilíngues, preparo e cuidados
- Cinco destinos que filtram o catálogo; conferência de uma lista inteira de uma vez
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código

## Interface

![ARA 1056](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. (Go, só biblioteca padrão)

```bash
./bin/ara1056 demo --lang pt
./bin/ara1056 where "caixa de pizza" --lang pt
./bin/ara1056 check exemplo/items.json --lang pt
./bin/ara1056 grafico assets/grafico.svg
./bin/ara1056 serve   # http://127.0.0.1:10560
make check
```

Use `--lang pt` ou `--lang es` em `demo`, `where` e `check` para saída em português ou espanhol (inglês é o padrão).

## Demo determinística

```text
ARA 1056 — Guia de Reciclagem (demo, 2026-12-17)
- plastic bottle           -> RECICLAR                           Garrafa plástica (PET)
- caixa de pizza           -> COMPOSTAR                          Caixa de pizza engordurada
- pilha                    -> COLETA ESPECIAL                    Pilha / bateria
- banana peel              -> COMPOSTAR                          Casca de banana / restos de fruta
- camiseta                 -> REUTILIZAR / DOAR                  Roupa velha / camiseta
- aceite de cocina usado   -> COLETA ESPECIAL                    Óleo de cozinha usado
- mystery gadget xyz       -> DESCONHECIDO — CONFIRA A REGRA LOCAL Item desconhecido
7 itens · 6 conhecidos · recycle 1 · special 2 · compost 2 · reuse 1 · unknown 1 · catálogo de 25 itens. As regras locais variam — este guia não substitui sua cidade ou serviço de coleta.
```

## Exemplo de entrada

Veja [`exemplo/items.json`](exemplo/items.json) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline. Os nomes podem misturar EN, PT e ES livremente.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1056","porta":10560}` |
| GET | `/api/demo?lang=en\|pt\|es` | resumo da demo determinística |
| GET | `/api/catalog?lang=en\|pt\|es` | catálogo completo localizado + contagens |
| POST | `/api/check` | classifica `{"items":[...],"lang":"pt"}` |

## Testes

```bash
make test
make check   # testes + diff byte a byte do gráfico + demo + exemplo
```

Os testes cobrem busca por aliases trilíngues (exata, sem acento/caixa, por contenção), orientação para item desconhecido, completude do catálogo nos três idiomas, a API e que os dicionários da página têm o mesmo conjunto de chaves em EN/PT/ES, com inglês padrão.

## Privacidade

Roda só em `127.0.0.1:10560`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Isto é **orientação genérica, não um regulamento oficial**. As regras de reciclagem e descarte variam muito por cidade, bairro e condomínio — o que é aceito na coleta comum num lugar pode exigir coleta especial em outro. O ARA 1056 **não** substitui sua prefeitura, serviço de coleta ou programa oficial de resíduos perigosos. Para pilhas, químicos, remédios, eletrônicos e qualquer item perigoso, siga sempre a orientação oficial local; na dúvida, confira a regra local antes de descartar.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
