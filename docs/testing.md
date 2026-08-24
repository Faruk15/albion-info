# Testes

O projeto segue TDD: cada comportamento novo deve comecar com um teste falhando, depois receber a menor implementacao que faca o teste passar.

## Rodar todos os testes

```sh
go test ./...
```

## Rodar analise estatica

```sh
go vet ./...
```

## Estrategia

- `parser`: table-driven tests para exemplos e validacoes.
- `resolver`: fixtures locais para metadata, sem rede nos testes.
- `albionapi`: `httptest` para sucesso, status HTTP, JSON invalido, vazio e timeout.
- `market`: fakes para API e resolvers.
- `bot`: fakes para service e envio de mensagens.
- `cache`: testes de hit, expiracao e sobrescrita.
- `logging`: verifica configuracao do logger estruturado.

## Adicionar novos testes

1. Escreva o teste com o comportamento desejado.
2. Rode o pacote especifico e confirme a falha.
3. Implemente o minimo necessario.
4. Rode o pacote novamente.
5. Rode `go test ./...` antes de finalizar.
