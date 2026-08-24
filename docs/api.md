# Albion Online Data API

Base URL usada pelo projeto:

```text
https://west.albion-online-data.com/api/v2
```

## Preco atual

```text
GET /stats/prices/{item_ids}.json?locations={locations}
```

Campos usados:

- `item_id`
- `city`
- `sell_price_min`
- `sell_price_min_date`
- `sell_price_max`
- `buy_price_max`
- `buy_price_max_date`

O bot exibe preferencialmente `sell_price_min`, que representa o menor preco de venda encontrado.

Quando a API retorna multiplas linhas para o mesmo item e cidade por causa de qualidades diferentes, o bot consolida a resposta em uma linha por cidade e escolhe o menor `sell_price_min` positivo. Linhas com `sell_price_min` igual a zero e data `0001-01-01` sao tratadas como ausencia de dado de venda.

## Historico

```text
GET /stats/history/{item_ids}.json?date={date}&end_date={end_date}&locations={locations}&time-scale=24
```

Campos usados:

- `location`
- `item_id`
- `quality`
- `data[].timestamp`
- `data[].avg_price`
- `data[].item_count`

O bot usa o bucket mais proximo da data desejada para 7, 15 e 30 dias.

## Encantamento versus qualidade

Encantamento faz parte do ID do item:

```text
T6_SHOES_LEATHER_SET2@2
```

Qualidade nao e encantamento. O parametro `qualities` da API representa qualidade do item e nao deve ser usado para consultar encantamento.

## Metadados

O resolver usa `items.json` do Albion Online Data Project para transformar nomes localizados em IDs base. O arquivo e salvo em `data/items.json` na primeira execucao.

O `items.json` contem entradas por tier e encantamento, como `T4_SHOES_LEATHER_SET2@4`. O resolver remove o prefixo de tier e qualquer sufixo `@n` para guardar somente o ID base, por exemplo `SHOES_LEATHER_SET2`. O service entao monta o ID final a partir do tier e encantamento informados pelo usuario.

Para itens localizados que incluem o nivel no nome, como `Sapatos de Assassino do Adepto`, o resolver tambem cria aliases curtos sem o sufixo de tier, como `sapatos de assassino`. Para sapatos/botas em portugues, tambem aceita aliases comuns como `botas de assassino` e `botas do assassino`.

## Imagem do item

A API de mercado nao retorna imagem do item. Para exibir imagem no Discord, o bot monta a URL do render oficial do Albion Online com o ID final consultado:

```text
https://render.albiononline.com/v1/item/{ITEM_ID}.png
```

Exemplos:

```text
https://render.albiononline.com/v1/item/T6_SHOES_LEATHER_SET2@2.png
https://render.albiononline.com/v1/item/T6_WOOD_LEVEL2@2.png
```

## Recursos coletaveis

Recursos usam uma regra diferente de equipamentos:

- Sem encantamento: `T6_WOOD`
- Com encantamento: `T6_WOOD_LEVEL2@2`

Aliases suportados:

- `madeira` -> `WOOD`
- `pedra` -> `ROCK`
- `minerio` / `minério` -> `ORE`
- `pelego` -> `HIDE`
- `fibra` -> `FIBER`

Encantamentos de recursos existem a partir do Tier 4. O bot permite `.1` a `.4` para os recursos mapeados e monta o ID esperado mesmo quando uma variante rara nao aparece no metadata local por falta de venda recente.
