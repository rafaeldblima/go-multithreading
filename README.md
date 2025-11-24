# Desafio Multithreading - Consulta de CEP

Este projeto implementa um desafio de multithreading em Go que consulta duas APIs de CEP simultaneamente e retorna o resultado da API mais rápida.

## Descrição

O programa faz requisições simultâneas para duas APIs:
- **BrasilAPI**: https://brasilapi.com.br/api/cep/v1/{cep}
- **ViaCEP**: http://viacep.com.br/ws/{cep}/json/

## Requisitos Implementados

- ✅ Requisições simultâneas usando goroutines
- ✅ Retorna apenas a resposta da API mais rápida
- ✅ Descarta a resposta mais lenta
- ✅ Exibe os dados do endereço no command line
- ✅ Informa qual API enviou a resposta
- ✅ Timeout de 1 segundo implementado

## Como Executar

```bash
go run main.go
```

## Como Funciona

1. O programa cria duas goroutines, uma para cada API
2. Cada goroutine faz a requisição HTTP e envia o resultado para um canal
3. O `select` aguarda a primeira resposta ou o timeout de 1 segundo
4. A primeira resposta que chegar é exibida, e a outra é descartada

## Exemplo de Saída

```
API mais rápida: BrasilAPI

CEP: 01153000
Rua: Rua Vitorino Carmilo
Bairro: Barra Funda
Cidade: São Paulo
Estado: SP
```

## Estrutura do Código

- `BrasilAPIResponse`: struct para mapear a resposta da BrasilAPI
- `ViaCEPResponse`: struct para mapear a resposta do ViaCEP
- `Result`: struct que contém o nome da API e o endereço formatado
- Uso de `channels` para comunicação entre goroutines
- Uso de `select` com `time.After` para implementar o timeout
