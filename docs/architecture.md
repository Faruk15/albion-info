# Arquitetura

O projeto e dividido em pacotes pequenos dentro de `internal/`.

- `config`: carrega autenticacao sensivel do ambiente e expoe defaults internos.
- `cache`: cache em memoria com TTL.
- `resolver`: normalizacao de texto, aliases de cidades e resolucao de itens via metadata.
- `parser`: interpreta comandos `!market`.
- `albionapi`: cliente HTTP para Albion Online Data Project.
- `market`: orquestra parser, resolvers, API e formatacao.
- `bot`: camada fina de Discord, delegando regras para `market.Service`.
- `logging`: configuracao central de `log/slog`.

Fluxo principal:

1. Discord recebe uma mensagem.
2. `bot.Handler` ignora bots e mensagens fora de `!market`.
3. `market.Service` parseia o comando.
4. O resolver transforma nome amigavel em ID base.
5. O service monta `T{tier}_{base}` ou `T{tier}_{base}@{enchant}`.
6. `albionapi.Client` consulta preco atual e, se houver cidade, historico.
7. `market.Formatter` retorna uma ou mais mensagens Markdown.
8. `market.Service` anexa a URL de imagem do render oficial do Albion ao primeiro resultado.
9. `bot.DiscordMessenger` envia embed com thumbnail quando ha imagem, ou texto simples para help/erros.

Dependencias externas ficam atras de interfaces para manter testes locais e deterministicos.

Todos os fluxos principais registram logs estruturados com o campo `flow`. Isso permite acompanhar a mensagem desde o Discord, passando por parser, resolver, API e formatter, sem registrar tokens ou segredos.
