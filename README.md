# Albion Market Discord Bot

Bot de Discord em Go para consultar precos de itens do Albion Online usando a API publica do Albion Online Data Project no servidor Americas/West.

## Funcionalidades

- Comando principal `!market`.
- Consulta preco atual em todas as cidades suportadas.
- Consulta historico de hoje, 7, 15 e 30 dias quando uma cidade e informada.
- Suporte a tier e encantamento, como `6.2`.
- Resolucao de nomes de itens via `items.json` do Albion Online Data Project, com cache local em `data/items.json`.
- Imagem do item na resposta do Discord usando o render oficial do Albion Online.
- Mensagens amigaveis para erros de item, cidade, tier e encantamento.

## Pre-requisitos

- Go 1.22 ou superior.
- Um bot criado no Discord Developer Portal.
- Message Content Intent habilitado para o bot.

## Criar o bot no Discord Developer Portal

1. Acesse <https://discord.com/developers/applications>.
2. Crie uma aplicacao.
3. Em `Bot`, crie o bot e copie o token.
4. Habilite `Message Content Intent`.
5. Em `OAuth2 > URL Generator`, selecione `bot` e permissoes para enviar mensagens e anexar embeds (`Embed Links`).
6. Use a URL gerada para adicionar o bot ao seu servidor.

## Configuracao

Copie `.env.example` para `.env` se usar algum carregador externo de ambiente, ou exporte as variaveis antes de rodar:

```sh
export DISCORD_TOKEN="seu-token"
export DISCORD_APPLICATION_ID="opcional"
```

Somente dados sensiveis de autenticacao usam variaveis de ambiente. Prefixo, URL da API, timeouts, TTLs e caminho de cache sao constantes internas do codigo.

## Rodar localmente

```sh
go run ./cmd/bot
```

Na primeira execucao, o resolver baixa metadados de itens e salva em `data/items.json`.

## Logs

O bot escreve logs estruturados em texto no stdout. Eles incluem o campo `flow`, que ajuda a seguir a execucao:

- `startup`: inicializacao, config, Discord e metadata.
- `discord_message`: mensagem recebida e resposta preparada.
- `parse`: parsing do comando `!market`.
- `item_resolver`: resolucao do nome do item e cache de metadata.
- `city_resolver`: resolucao de alias de cidade.
- `albion_api`: chamadas HTTP, cache hit/miss e quantidade de registros.
- `market_service`: ID final consultado, precos selecionados e mensagens geradas.
- `discord_send`: envio das mensagens para o Discord.

O token do Discord nao e logado.

## Rodar com Docker

Build da imagem:

```sh
docker build -t albion-market-discord-bot .
```

Execucao:

```sh
docker run --rm --env-file .env \
  albion-market-discord-bot
```

Para persistir o cache de metadados entre execucoes:

```sh
mkdir -p data
sudo chown -R "$(id -u):$(id -g)" data

docker run --rm \
  --env-file .env \
  --user "$(id -u):$(id -g)" \
  -v "$(pwd)/data:/app/data" \
  albion-market-discord-bot
```

O `--user "$(id -u):$(id -g)"` faz o processo no container gravar o cache com o mesmo usuario do host, evitando `permission denied` no volume `data/`.

## Testes

```sh
go test ./...
go vet ./...
```

## Exemplos de comandos

```text
!market help
!market botas de assassino
!market botas de assassino 6
!market botas de assassino 6.2
!market botas de assassino 6.2 bridgewatch
!market madeira 6.2
!market fibra 7.1 lymhurst
```

Se o tier nao for informado, o bot usa Tier 4. Encantamento e informado com ponto: `6.2` significa Tier 6 encantamento 2.

Para recursos coletaveis, informe apenas o tipo: `madeira`, `pedra`, `minerio`, `pelego` ou `fibra`.

## Cidades suportadas

- Bridgewatch: `bridgewatch`, `bridge`, `bw`
- Caerleon: `caerleon`, `caer`
- Fort Sterling: `fort sterling`, `fortsterling`, `fs`
- Lymhurst: `lymhurst`, `lym`
- Martlock: `martlock`, `mart`
- Thetford: `thetford`, `thet`
- Brecilien: `brecilien`, `brec`
- Black Market: `black market`, `blackmarket`, `bm`

## Observacao sobre dados

Os dados dependem do Albion Online Data Project. Alguns itens, cidades ou periodos podem estar ausentes ou desatualizados se nenhum cliente enviou dados recentes.
