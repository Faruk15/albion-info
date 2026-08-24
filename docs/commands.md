# Comandos

## Ajuda

```text
!market help
```

Mostra uso, exemplos, cidades aceitas e explicacao de tier e encantamento.

## Consulta sem cidade

```text
!market botas de assassino
!market botas de assassino 6
!market botas de assassino 6.2
!market madeira 6.2
!market minerio 5.3
```

Quando a cidade nao e informada, o bot consulta preco atual em todas as cidades suportadas. Se o tier nao for informado, usa Tier 4. Se o encantamento nao for informado, usa item sem encantamento.

## Consulta com cidade

```text
!market botas de assassino 6.2 bridgewatch
!market botas de assassino 6 black market
!market fibra 6.2 lymhurst
```

Quando a cidade e informada, o bot retorna preco atual, 7 dias, 15 dias, 30 dias e tendencia.

## Formato de tier

- `6`: Tier 6 sem encantamento.
- `6.2`: Tier 6 com encantamento 2.
- Tier aceito: 1 a 8.
- Encantamento aceito: 0 a 4.

## Recursos coletaveis

Para recursos, use apenas o tipo do recurso:

- `madeira`
- `pedra`
- `minerio` ou `minério`
- `pelego`
- `fibra`

Exemplos:

```text
!market madeira 6
!market madeira 6.2
!market pedra 5.3 bridgewatch
!market fibra 7.1 lymhurst
```

Internamente, recursos encantados usam o formato da API `LEVELn@n`, por exemplo `T6_WOOD_LEVEL2@2`. Mesmo quando um recurso raro nao aparece no metadata local por falta de venda recente, o bot ainda monta o ID esperado.
