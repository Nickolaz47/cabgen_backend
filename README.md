# Cabgen Backend

[English Version (Versão em Inglês)](./README.en.md) | [Changelog](./CHANGELOG.md)

Backend da plataforma **CABGen**, desenvolvido em **Go** utilizando o framework **Gin**.
Este projeto é uma reescrita do backend original do site [CABGen](https://cabgen.fiocruz.br/pt), com foco em desempenho, manutenibilidade e organização de código.

## Índice

1. [Principais Mudanças em Relação à Versão Anterior](#principais-mudanças-em-relação-à-versão-anterior)
2. [Tecnologias](#tecnologias)
3. [Estrutura do Projeto](#estrutura-do-projeto)
4. [Instalação](#instalação)
5. [Configuração](#configuração)
6. [Executando a API](#executando-a-api)
7. [Seed](#seed)
8. [Internacionalização (i18n)](#internacionalização-i18n)
9. [Formato das Respostas e Códigos HTTP](#formato-das-respostas-e-códigos-http)
10. [Endpoints](#endpoints)
11. [Organização do Diretório de Uploads](#organização-do-diretório-de-uploads)
12. [Testes](#testes)
13. [Padrões de Código](#padrões-de-código)
14. [Middlewares](#middlewares)
15. [Logs](#logs)
16. [Banco de Dados](#banco-de-dados)
17. [Workers Assíncronos](#workers-assíncronos)

## Principais Mudanças em Relação à Versão Anterior

Em comparação ao backend legado em **Node.js/EJS + MongoDB** (`aureus_backend`) e ao script isolado de pipeline em **Python** (`cabgen_pipeline`):

| Aspecto | Versão Anterior (EJS / Python) | Nova Versão (Go) |
| --- | --- | --- |
| **Arquitetura** | Monolito Node.js + Express + EJS com rotas concentradas sem separação em camadas | API REST desacoplada em **Go + Gin**, organizada em camadas (`model -> repository -> service -> handler -> route`) com DTOs, presenters, `apperrors` e DI manual |
| **Banco de Dados** | MongoDB (Mongoose, sem integridade referencial nem migrations) | **PostgreSQL (`>= 18`)** com **pgx/v5**, queries tipadas via **sqlc** e migrations versionadas com **Goose** |
| **Pipeline Bioinformático** | Script Python separado fazendo *polling* no MongoDB a cada 5 min (`schedule`), sobrescrevendo análises anteriores e aceitando apenas pares FastQ | Unificado no mesmo repositório em Go com fila **Asynq + Redis** (sem *polling*), histórico de análises por amostra, suporte a FASTA-only (`GENOME`), criação em lote, cancelamento, registro de versões das ferramentas e classificação de erros com orientação ao usuário |
| **Autenticação e Segurança** | `express-session` em memória, sem rate limit ou auditoria | JWT em cookies (`HttpOnly`) com refresh token, verificação de `Origin`, rate limiting por rota e trilha de auditoria assíncrona |
| **Uploads** | Arquivos salvos em diretório compartilhado | Isolamento por `users/{user_id}/samples/{sample_id}/analyses/{analysis_id}/` usando UUIDs validados |
| **E-mails e Suporte** | Envio síncrono no contato e dentro do pipeline | Worker dedicado (`worker-email` via Asynq/Redis), sistema de tickets com conversa interna via link único e envio individual/broadcast pelo painel admin |
| **Observabilidade e i18n** | Logs simples (`morgan` / por amostra) e traduções em views EJS | Logs JSON estruturados (`zap`) correlacionados por `request_id`/`task_id` e i18n centralizado (`pt-BR`, `en-US`, `es-ES`) na API, erros de análise e e-mails |
| **Qualidade e Exportação** | Sem suíte de testes automatizados | Testes unitários por camada, testes de integração com PostgreSQL real (Testcontainers) e exportação em lote (TSV/dashboard) |

## Tecnologias

- [Go](https://go.dev/) `>= 1.24.0`
- [Gin](https://gin-gonic.com/)
- [PostgreSQL](https://www.postgresql.org/) `>= 18`
- [pgx](https://github.com/jackc/pgx) (driver)
- [sqlc](https://sqlc.dev/) (queries SQL tipadas)
- [Goose](https://github.com/pressly/goose) (migrations)
- [go-i18n](https://github.com/nicksnyder/go-i18n)

## Estrutura do Projeto

### Estrutura das Pastas

```bash
.
├── cmd/                     # Ponto de entrada da aplicação
│   └── server/
│       └── main.go          # Inicialização da API
├── internal/                # Código interno (não exportável)
│   ├── apperrors/           # Sentinel errors e tipos de erro da aplicação
│   ├── auth/                # Autenticação (JWT e Cookies)
│   ├── config/              # Carregamento das variáveis de ambiente
│   ├── container/           # Inicialização de repositórios, services e handlers
│   ├── db/                  # Configuração e conexão com o banco
│   ├── dtos/                # DTOs de entrada (inputs) e filtros
│   ├── email/               # Envio e configuração de emails
│   ├── handlers/            # Controllers (Gin) e mapeamento de erros HTTP
│   ├── logging/             # Configuração e controle de logs
│   ├── middlewares/         # Middlewares da aplicação
│   ├── migrations/          # Migrations SQL (Goose)
│   ├── models/              # Entidades de domínio
│   ├── pipeline/            # Processamento das amostras
│   ├── presenters/          # Structs *Response e conversores HTTP (To*Response)
│   ├── queries/             # Queries SQL de entrada do sqlc
│   ├── queue/               # Definição de tarefas e workers assíncronos (Redis/asynq)
│   ├── repositories/        # Acesso e queries ao banco de dados
│   ├── responses/           # Padronização de respostas HTTP
│   ├── routes/              # Definição das rotas/endpoints
│   ├── security/            # Criptografia e hashing de senhas
│   ├── services/            # Regras de negócio
│   ├── sqlc/                # Código gerado pelo sqlc
│   ├── testutils/           # Utilitários para testes
│   ├── translation/         # Internacionalização (i18n)
│   ├── utils/               # Funções utilitárias
│   └── validations/         # Validação de entradas
├── go.mod
├── go.sum
└── README.md
```

### Estrutura do Código

O código segue uma arquitetura em camadas com inversão de dependências (interfaces definidas pelo consumidor):

- **`models`**: entidades de domínio da aplicação.
- **`dtos`**: structs de entrada (`*Input`) e filtros de consulta (`*Filter`).
- **`repositories`**: acesso e queries ao banco de dados via `sqlc.Queries` (`pgx/v5`).
- **`services`**: regras de negócio retornando entidades de `models` (definem as interfaces de repositório e nunca importam `presenters`).
- **`presenters`**: structs `*Response`, `SelectOption` e funções `To*Response` para serialização HTTP.
- **`handlers`**: recebimento de requisições HTTP, validação, definição das interfaces de serviço, conversão via `presenters` e mapeamento de erros via `handlererrors/`.
- **`routes`**: registro das rotas/endpoints.

Logo, para a construção de novos recursos, deve-se seguir esta ordem:
model / dtos / presenters -> repository -> service -> handler -> route

## Instalação

### Pré-requisitos

- [Go](https://go.dev/dl/) `>= 1.24.0`
- [PostgreSQL](https://www.postgresql.org/download/) `>= 18`
- [Docker](https://docs.docker.com/get-docker/) ou [Podman](https://podman.io/docs/installation)
- [Just](https://just.systems/) (opcional, para command runner)

### Passos

```bash
git clone [https://github.com/Nickolaz47/cabgen_backend.git](https://github.com/Nickolaz47/cabgen_backend.git)
cd cabgen_backend
go mod tidy
```

## Configuração

Crie um arquivo `.env` na raiz do projeto com as seguintes variáveis:

```env
# Banco de dados
DB_HOST=
DB_USER=
DB_PASSWORD=
DB_NAME=
DB_SSLMODE=disable   # Modo TLS do PostgreSQL (disable | require | verify-full ...)

# JWT
SECRET_ACCESS_KEY=
SECRET_REFRESH_KEY=

# Frontend
FRONTEND_URL=          # Ex: http://localhost:3000

# API
PORT=                  # Ex: 8080
ENVIRONMENT=           # dev | prod
API_HOST=              # Ex: http://localhost:8080
MAX_UPLOAD_SIZE_MB=    # Limite de upload em MB (ex: 10240; padrão 10240)
APP_ROOT=              # Sobrescreve o diretório raiz do projeto (auto-detectado se vazio)

# Usuário administrador padrão
ADMIN_PASSWORD=

# Plataforma
PLATFORM_STATUS=       # ok | platformInTesting | maintenance | adminOnly | analysisDisabled

# Configuração de email
SENDER_EMAIL=
SENDER_LOGIN=          # usuário de autenticação no SMTP (se vazio, usa SENDER_EMAIL)
SENDER_PASSWORD=
SMTP_HOST=
SMTP_PORT=

# Redis URL
REDIS_URL=

# Logging
LOG_LEVEL=              # debug | info | warn | error (padrão: info)

# Worker de Análise — Recursos e concorrência (obrigatório)
ANALYSIS_CONCURRENCY=   # Nº de análises simultâneas
ANALYSIS_CPU=           # Limite de CPUs por análise (ex: 6.0)
ANALYSIS_RAM=           # Limite de RAM por análise (ex: 24G)

# Worker de Análise — Caminhos das ferramentas bioinformáticas
FASTQC_PATH=
UNICYCLER_PATH=
SPADES_PATH=
CHECKM_PATH=
KRAKEN2_PATH=
KRAKEN_DB_PATH=
BAKTA_DB_PATH=
FASTANI_PATH=
ABRICATE_PATH=
MLST_PATH=
RESFINDER_DB_PATH=

# Worker de Análise — Caminhos dos bancos de dados
CHECKM_DATA_PATH=
POLI_DB_PSEUDO=
POLI_DB_KLEB=
POLI_DB_ENTERO=
POLI_DB_ACINETO=
OTHER_DB_PSEUDO=
OTHER_DB_KLEB=
OTHER_DB_ENTERO=
OTHER_DB_ACINETO=
FASTANI_LIST_KLEB=
FASTANI_LIST_ENTERO=
FASTANI_LIST_ACINETO=
```

> **Nota:** com `ENVIRONMENT` diferente de `dev`, a API falha no boot se `SECRET_ACCESS_KEY`, `SECRET_REFRESH_KEY`, `ADMIN_PASSWORD` ou `SENDER_PASSWORD` estiverem vazias. Em dev os segredos podem ficar vazios.

## Executando a API

### Ambiente de Desenvolvimento

O projeto utiliza **Air** para hot reload.

#### Instalação do Air

```bash
go install [github.com/cosmtrek/air@latest](https://github.com/cosmtrek/air@latest)
```

#### Execução

```bash
air
```

No arquivo `air.toml`, certifique-se de que o comando de build está configurado corretamente:

```toml
[build]
cmd = "go build -o ./tmp/main ./cmd/server/main.go"
```

### Ambiente de Produção

#### Execução Manual

1. Compile o binário:

```bash
go build -o cabgen-backend ./cmd/server
```

2. Execute a aplicação:

```bash
./cabgen-backend
```

#### Just (Command Runner)

O projeto inclui um `justfile` para facilitar comandos comuns (requer [Just](https://just.systems/) instalado).

| Comando | Descrição |
| --- | --- |
| `just up` | Sobe containers Docker com build |
| `just down` | Para containers Docker |
| `just build` | Reconstrói imagens Docker |
| `just restart` | Reinicia containers Docker |
| `just status` | Mostra status dos containers Docker |
| `just logs` | Logs de todos os containers Docker |
| `just logs-api` | Logs da API (Docker) |
| `just logs-worker` | Logs dos workers (Docker) |
| `just backup` | Backup do banco de dados (Docker) |
| `just restore <arquivo>` | Restaura backup do banco (Docker) |
| `just up-podman` | Sobe containers Podman (rootless) |
| `just down-podman` | Para containers Podman |
| `just build-podman` | Reconstrói imagens Podman |
| `just restart-podman` | Reinicia containers Podman |
| `just status-podman` | Mostra status dos containers Podman |
| `just logs-podman` | Logs de todos os containers Podman |
| `just logs-api-podman` | Logs da API (Podman) |
| `just logs-worker-podman` | Logs dos workers (Podman) |
| `just backup-podman` | Backup do banco de dados (Podman) |
| `just restore-podman <arquivo>` | Restaura backup do banco (Podman) |
| `just release <versão>` | Cria tag SemVer anotada e faz push (ex.: `just release 2.3.0`) |

O `justfile` carrega automaticamente as variáveis do `.env`.

## Seed

Na inicialização, a API executa o seed automático das seguintes entidades a partir dos arquivos JSON em `jsons/`:

- `countries.json`
- `microorganisms.json`
- `origins.json`
- `sequencers.json`
- `laboratories.json`
- `sample_sources.json`
- `health_services.json`

Cada tabela é populada apenas se estiver vazia. Os arquivos JSON podem ser mantidos fora do controle de versão via `.gitignore`.

## Internacionalização (i18n)

Idiomas suportados:

- pt-BR
- en-US
- es-ES

O idioma é detectado via header `Accept-Language`. Caso ele não seja enviado, o idioma padrão será o en-US.

### Comportamento em listagens e buscas

Para alguns recursos que possuem dados traduzidos (como **origens** e **fontes da amostra**), o idioma informado influencia diretamente o resultado das operações de **listagem** e **busca**.

Nesses casos:

- Apenas a tradução correspondente ao idioma solicitado será retornada;
- As demais traduções não são incluídas na resposta;
- As buscas textuais consideram exclusivamente o idioma ativo.

## Formato das Respostas e Códigos HTTP

A API utiliza um formato de resposta padronizado, composto pelos seguintes campos:

```json
{
  "data": {},
  "message": "",
  "error": ""
}
```

### Campos da Resposta

#### **data**
Utilizado para retornar dados da API.
Está presente nos seguintes casos:

- Respostas de leitura (`GET`)
- Criação de recursos (`POST`)
- Atualização de recursos (`PUT`)

#### **message**

Utilizado para mensagens informativas de sucesso.
Está presente principalmente em:

- Criação de recursos (`POST`)
- Remoção de recursos (`DELETE`)

#### **error**

Presente **exclusivamente** quando ocorre algum erro durante o processamento da requisição.
Contém uma mensagem descritiva do problema.

### Comportamento por Método HTTP

| Método | Campos retornados |
| --- | --- |
| GET | `data` |
| POST | `data`, `message` |
| PUT | `data` |
| DELETE | `message` |

### Códigos de Status HTTP

A API utiliza os seguintes códigos de status HTTP:

| Código | Descrição |
| --- | --- |
| 200 | Requisição processada com sucesso |
| 201 | Recurso criado com sucesso |
| 400 | Entrada inválida ou parâmetro de rota em formato incorreto (ex: UUID inválido) |
| 401 | Requisição sem token de autenticação |
| 403 | Usuário desativado ou token de acesso expirado |
| 404 | Recurso não encontrado |
| 409 | Tentativa de criação de recurso duplicado |
| 410 | Recurso válido, mas não encontrado (apagado) |
| 500 | Erro interno inesperado |

## Endpoints

Os endpoints estão organizados em três níveis de acesso:

- **Público**: não requer autenticação
- **Common**: requer autenticação
- **Admin**: acesso restrito a administradores

> **Nota de paginação:** as listagens de utilizadores (`GET /api/admin/users`), amostras (`GET /api/samples`, `GET /api/admin/samples`) e análises (`GET /api/analyses`, `GET /api/admin/analyses`) aceitam o query param `?page=N` (página 1-based, padrão `1`, 100 itens por página) e devolvem `total_pages` no corpo da resposta. As análises e amostras vêm ordenadas do mais recente para o mais antigo (`created_at DESC`); os utilizadores, em ordem alfabética de username. Uma página inválida (não numérica, menor que `1` ou acima de `1.000.000`) retorna `400`.

### Público

#### Health Check

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/health` | Verifica o status da API |

#### Autenticação

| Método | Endpoint | Descrição |
| --- | --- | --- |
| POST | `/api/auth/register` | Cadastro de usuário (necessita ativação) |
| POST | `/api/auth/login` | Login e retorno de tokens JWT via cookies |
| POST | `/api/auth/refresh` | Renovação do token de acesso |
| POST | `/api/auth/forgot-password` | Solicitação de redefinição de senha |
| POST | `/api/auth/reset-password` | Redefinição de senha |
| POST | `/api/auth/logout` | Logout do usuário (funciona com ou sem sessão ativa) |

> **Nota:** o body do cadastro inclui `is_part_of_network` (booleano obrigatório), auto-declarado no registro. Somente administradores podem alterá-lo depois; o usuário o vê em `/api/users/me`.

#### Países

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/countries` | Lista todos os países |

#### Contato

| Método | Endpoint | Descrição |
| --- | --- | --- |
| POST | `/api/contact` | Cria um ticket de contato |
| GET | `/api/contact/tickets/:token` | Retorna um ticket público e suas mensagens via token |
| POST | `/api/contact/tickets/:token/messages` | Envia uma resposta pública em um ticket via token |

#### Métricas

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/metrics` | Retorna métricas gerais da plataforma (total de amostras, países, espécies e genes de resistência) |

### Common

#### Autenticação

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/auth/me` | Retorna os dados do usuário autenticado |

#### Usuário

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/users/me` | Dados do usuário autenticado |
| GET | `/api/users/me/metrics` | Métricas das análises do usuário autenticado (por status, por tipo com duração média/p95, principais espécies, genes de resistência todos ordenados por frequência e amostras por mês nos últimos 12 meses) |
| PUT | `/api/users/me` | Atualiza dados do usuário |
| POST | `/api/users/me/update-password` | Atualiza a senha do usuário autenticado |
| POST | `/api/users/me/request-email-update` | Solicita a atualização de e-mail e envia um link de confirmação |
| POST | `/api/users/me/confirm-email-update` | Confirma a atualização de e-mail usando o token do link |
| DELETE | `/api/users/me` | Deleta a conta do usuário autenticado |

#### Amostra

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/samples` | Lista todas as amostras do usuário (input: código da origem, busca parcial) |
| GET | `/api/samples/:sampleId` | Retorna uma amostra específica |
| POST | `/api/samples` | Cria uma nova amostra |
| GET | `/api/samples/download/template` | Faz o download do template .xlsx para preenchimento de amostras |
| POST | `/api/samples/table` | Cria amostras em lote a partir de uma planilha .xlsx |
| PUT | `/api/samples/:sampleId/upload` | Faz upload dos arquivos (FASTQ/FASTA) |
| PUT | `/api/samples/:sampleId` | Atualiza os dados de uma amostra |
| DELETE | `/api/samples/:sampleId` | Deleta uma amostra |

#### Análise

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/analyses` | Lista todas as análises do usuário (filtros: originCode — código da origem, parcial; type — exato: GENOME, FASTQC, COMPLETE) |
| GET | `/api/analyses/:analysisId` | Retorna uma análise específica |
| GET | `/api/analyses/:analysisId/download/zip` | Faz o download do arquivo ZIP da análise |
| POST | `/api/analyses` | Cria e inicia uma nova análise |
| POST | `/api/analyses/batch` | Cria e inicia análises em lote para as amostras do usuário autenticado (máx. 100 IDs por requisição) |
| POST | `/api/analyses/download/tsv` | Faz o download em lote (TSV) |
| DELETE | `/api/analyses/:analysisId` | Deleta uma análise |

#### Select Options

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/select-options/enum` | Retorna os enums para os selects do frontend (papéis, táxons, gêneros, tipos de serviço de saúde e tipos de análise) |
| GET | `/api/select-options/form` | Retorna as entidades ativas para os selects do frontend (laboratórios, sequenciadores, serviços de saúde, origens, microrganismos e fontes da amostra) |

#### Cidades

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/cities` | Retorna as cidades brasileiras para o select do frontend |

### Admin

Os endpoints administrativos seguem o padrão CRUD completo para **Usuários**, **Origens**, **Sequenciadores**, **Fontes da Amostra**, **Laboratórios**, **Microorganismos**, **Serviços de Saúde**, **Amostras**, **Análises** e **Tickets**:

#### Usuário

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/admin/users` | Lista todos os usuários (filtros: input — nome, username ou email, parcial; userRole — exato: Admin, Collaborator; active — exato: true/false) |
| GET | `/api/admin/users/usernames` | Lista todos os usernames (ordem alfabética) para os selects de filtro |
| GET | `/api/admin/users/:id` | Retorna um usuário específico |
| POST | `/api/admin/users` | Cria um usuário já ativado |
| PUT | `/api/admin/users/:id` | Atualiza um usuário |
| PATCH | `/api/admin/users/:id/activate` | Ativa um usuário |
| PATCH | `/api/admin/users/:id/deactivate` | Desativa um usuário |
| DELETE | `/api/admin/users/:id` | Deleta um usuário |

#### País

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/admin/countries` | Lista todos os países |
| GET | `/api/admin/countries/:code` | Retorna um país específico |
| GET | `/api/admin/countries/search` | Procura países pelo nome (name: nome no idioma da requisição, parcial) |
| POST | `/api/admin/countries` | Cria um novo país |
| PUT | `/api/admin/countries/:code` | Atualiza um país |
| DELETE | `/api/admin/countries/:code` | Deleta um país |

#### Origem

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/admin/origins` | Lista todas as origens |
| GET | `/api/admin/origins/:id` | Retorna uma origem específica |
| GET | `/api/admin/origins/search` | Procura origens pelo nome (name: nome no idioma da requisição, parcial) |
| POST | `/api/admin/origins` | Cria uma nova origem |
| PUT | `/api/admin/origins/:id` | Atualiza uma origem |
| DELETE | `/api/admin/origins/:id` | Deleta uma origem |

#### Sequenciador

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/admin/sequencers` | Lista todos os sequenciadores |
| GET | `/api/admin/sequencers/:id` | Retorna um sequenciador específico |
| GET | `/api/admin/sequencers/search` | Procura sequenciadores (brandOrModel: marca ou modelo, parcial) |
| POST | `/api/admin/sequencers` | Cria um novo sequenciador |
| PUT | `/api/admin/sequencers/:id` | Atualiza um sequenciador |
| DELETE | `/api/admin/sequencers/:id` | Deleta um sequenciador |

#### Fonte da Amostra

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/admin/sample-sources` | Lista todas as fontes da amostra |
| GET | `/api/admin/sample-sources/:id` | Retorna uma fonte da amostra específica |
| GET | `/api/admin/sample-sources/search` | Procura fontes da amostra (nameOrGroup: nome ou grupo no idioma da requisição, parcial) |
| POST | `/api/admin/sample-sources` | Cria uma nova fonte da amostra |
| PUT | `/api/admin/sample-sources/:id` | Atualiza uma fonte da amostra |
| DELETE | `/api/admin/sample-sources/:id` | Deleta uma fonte da amostra |

#### Laboratório

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/admin/laboratories` | Lista todos os laboratórios |
| GET | `/api/admin/laboratories/:id` | Retorna um laboratório específico |
| GET | `/api/admin/laboratories/search` | Procura laboratórios (nameOrAbbreviation: nome ou abreviação, parcial) |
| POST | `/api/admin/laboratories` | Cria um novo laboratório |
| PUT | `/api/admin/laboratories/:id` | Atualiza um laboratório |
| DELETE | `/api/admin/laboratories/:id` | Deleta um laboratório |

#### Microrganismo

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/admin/microorganisms` | Lista todos os microrganismos |
| GET | `/api/admin/microorganisms/:id` | Retorna um microrganismo específico |
| GET | `/api/admin/microorganisms/search` | Procura microrganismos (species: espécie ou variedade no idioma da requisição, parcial) |
| POST | `/api/admin/microorganisms` | Cria um novo microrganismo |
| PUT | `/api/admin/microorganisms/:id` | Atualiza um microrganismo |
| DELETE | `/api/admin/microorganisms/:id` | Deleta um microrganismo |

#### Serviços de Saúde

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/admin/health-services` | Lista todos os serviços de saúde |
| GET | `/api/admin/health-services/:id` | Retorna um serviços de saúde específico |
| GET | `/api/admin/health-services/search` | Procura serviços de saúde pelo nome (name, parcial) |
| POST | `/api/admin/health-services` | Cria um novo serviços de saúde |
| PUT | `/api/admin/health-services/:id` | Atualiza um serviços de saúde |
| DELETE | `/api/admin/health-services/:id` | Deleta um serviços de saúde |

#### Amostra

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/admin/samples` | Lista todas as amostras (input: código da origem, busca parcial) |
| GET | `/api/admin/samples/:sampleId` | Retorna uma amostra específica |
| POST | `/api/admin/samples` | Cria uma nova amostra |
| GET | `/api/admin/samples/download/template` | Faz o download do template .xlsx para preenchimento de amostras |
| POST | `/api/admin/samples/table` | Cria amostras em lote a partir de uma planilha .xlsx |
| PUT | `/api/admin/samples/:sampleId/upload` | Faz upload dos arquivos (FASTQ/FASTA) |
| PUT | `/api/admin/samples/:sampleId` | Atualiza os dados de uma amostra |
| DELETE | `/api/admin/samples/:sampleId` | Deleta uma amostra |

#### Análise

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/admin/analyses` | Lista todas as análises (filtros: originCode — código da origem, parcial; type — exato: GENOME, FASTQC, COMPLETE; username — username do dono, exato) |
| GET | `/api/admin/analyses/:analysisId` | Retorna uma análise específica |
| GET | `/api/admin/analyses/:analysisId/download/zip` | Faz o download do arquivo ZIP da análise |
| GET | `/api/admin/analyses/:analysisId/:fastqcReport` | Renderiza o relatório FastQC (HTML) de uma análise |
| POST | `/api/admin/analyses` | Cria e inicia uma nova análise |
| POST | `/api/admin/analyses/batch` | Cria e inicia análises em lote para as amostras de um usuário (máx. 100 IDs por requisição) |
| POST | `/api/admin/analyses/download/tsv` | Faz o download em lote (TSV) |
| POST | `/api/admin/analyses/download/dashboard` | Faz o download do dashboard das amostras da rede (TSV); 404 quando não há análises |
| PUT | `/api/admin/analyses/:analysisId` | Atualiza o status/resultados da análise |
| DELETE | `/api/admin/analyses/:analysisId` | Deleta uma análise |

#### Ticket

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/admin/tickets` | Lista todos os tickets (filtros: status — exato: OPEN, IN_PROGRESS, RESOLVED; admin — ID do administrador, exato) |
| GET | `/api/admin/tickets/:ticketId` | Retorna um ticket específico |
| GET | `/api/admin/tickets/:ticketId/messages` | Lista as mensagens de um ticket |
| POST | `/api/admin/tickets/:ticketId/messages` | Responde a um ticket como administrador |
| PUT | `/api/admin/tickets/:ticketId/assign` | Atribui um ticket a um administrador |
| PUT | `/api/admin/tickets/:ticketId/resolve` | Resolve um ticket |
| DELETE | `/api/admin/tickets/:ticketId` | Deleta um ticket |

#### E-mails

| Método | Endpoint | Descrição |
| --- | --- | --- |
| POST | `/api/admin/emails` | Envia um e-mail para um endereço arbitrário (payload: `email`, `subject`, `body`) |
| POST | `/api/admin/emails/users/:userId` | Enfileira um e-mail customizado para um usuário (payload: `subject`, `body`) |
| POST | `/api/admin/emails/broadcast` | Enfileira um e-mail customizado para todos os usuários ativos (payload: `subject`, `body`) |

> Os e-mails são enviados de forma assíncrona pelo worker de e-mail. O assunto e o corpo são tratados como texto simples e renderizados no template padrão do site, no idioma do usuário destinatário (para endereços arbitrários, o idioma da requisição).

#### Métricas

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/admin/metrics` | Retorna métricas gerais da plataforma (amostras, países, espécies, genes de resistência, usuários e amostras dentro e fora da rede, análises por status, análises por tipo com duração média/p95, genes de resistência mais frequentes, amostras por mês (janela deslizante de 12 meses) e tempo de fila média/p95, países mais frequentes e espécies) |

#### Tempo Decorrido

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/admin/elapsed-times` | Lista os registros de tempo decorrido das etapas do pipeline (filtro opcional `?step=FastQC\|Unicycler\|Bakta\|CheckM2\|Kraken2\|Species\|Abricate\|Coverage`) |
| GET | `/api/admin/elapsed-times/stats` | Retorna estatísticas agregadas por etapa (`total_runs`, `average_duration`, `min_duration`, `max_duration`, `p50_duration`, `p95_duration`, `p99_duration`; filtro opcional `?step=`) |
| GET | `/api/admin/elapsed-times/analyses/:analysisId` | Lista os tempos decorridos de uma análise específica |
| GET | `/api/admin/elapsed-times/analyses/:analysisId/total` | Retorna a duração total acumulada de uma análise (`analysis_id`, `total_duration`) |
| GET | `/api/admin/elapsed-times/:elapsedTimeId` | Retorna um registro de tempo decorrido por ID |
| DELETE | `/api/admin/elapsed-times/:elapsedTimeId` | Remove um registro de tempo decorrido por ID |

> Os tempos de execução (em milissegundos) são registrados automaticamente pelo `worker-analysis` ao concluir com sucesso cada etapa do pipeline (`FastQC`, `Unicycler`, `Bakta`, `CheckM2`, `Kraken2`, `Species`, `Abricate` e `Coverage`).

#### Auditoria

| Método | Endpoint | Descrição |
| --- | --- | --- |
| GET | `/api/admin/audit` | Lista os logs de auditoria (filtros: event — exato; source — IP, parcial; status — exato; date — dia em UTC; user — ID do usuário, exato) |
| GET | `/api/admin/audit/select-options` | Eventos de auditoria e usuários para os filtros da página |

Como funciona: o handler marca o evento de auditoria (`SetAuditEvent`), o `AuditMiddleware` completa o registro com o **status HTTP real** da resposta e o usuário autenticado, e o `AuditService` persiste de forma assíncrona (`source` = IP do cliente). Endpoints não marcados não geram registro.

- **Auditado**: autenticação completa (`register`, `login`, `refresh`, `forgot-password`, `reset-password`, `logout`, `me`), operações de conta (`/api/users/me/*`), `contact`, amostras (`/api/samples` e `/api/admin/samples`, eventos por escopo) e todos os endpoints admin (exceto o próprio `GET /api/admin/audit`)
- **Não auditado (por design)**: select-options, cidades e os endpoints públicos de leitura (países, health, metrics) — GETs anônimos ou de alto tráfego
- **Metadata** (`Audit.Metadata`, JSON): `auth_identity` — identificador tentado em fluxos anônimos (login, registro, redefinição de senha, contato); `analysis_id`, `sample_id` e `analysis_type` — tripé das operações de análise; `user_id`, `ticket_id`, `country_code`, etc. — alvo das mutações (ID criado em sucessos de create, alvo em falhas)

## Organização do Diretório de Uploads

O diretório de uploads é organizado da seguinte forma:

```bash
uploads/
└── users/
    └── {user_id}/
        └── samples/
            └── {sample_id}/
                ├── reads_R1.fastq
                ├── reads_R2.fastq
                ├── genome.fasta
                └── analyses/
                    └── {analysis_id}/
                        ├── qc/
                        ├── assembly/
                        ├── amr/
                        └── report/
```

> **Nota:** Para análises `FASTQC`, apenas os arquivos FastQ são necessários. Para análises `GENOME`, aceita-se tanto FastQ quanto FASTA. Para análises `COMPLETE`, FastQ é obrigatório.

- **`qc/`**: controle de qualidade dos reads brutos (FastQC).
- **`assembly/`**: tudo que deriva da montagem — contigs (Unicycler), cobertura, qualidade da montagem (CheckM2), identificação de espécie (Kraken2/FastANI) e anotação (Bakta).
- **`amr/`**: resultados de resistência, virulência, plasmídeos, MLST e mutações pontuais (ABRicate + ResFinder/VFDB/PlasmidFinder, `mlst`, BLASTx).
- **`report/`**: relatório final consolidado com os resultados clinicamente relevantes.

## Testes

### Executando Testes

```bash
# Executar todos os testes
go test ./...

# Executar com output verbose
go test -v ./...

# Executar pacote específico
go test ./internal/services/...
```

### Padrões de Teste

- **Table-driven tests**: testes parametrizados com slices de structs de caso
- **Mocks**: localizados em `internal/testutils/mocks/`
- **Test data factories**: builders de modelos em `internal/testutils/models/`
- **Test context helpers**: funções utilitárias em `internal/testutils/` para criação de contextos Gin e requests de teste
- **Banco de dados**: PostgreSQL real via [Testcontainers](https://golang.testcontainers.org/) (`postgres:18-alpine`), exigindo Docker. Um único container é iniciado por pacote de testes, as migrations rodam uma vez em um banco *template* e cada teste recebe uma cópia limpa e isolada dele

## Padrões de Código

### Arquitetura

O código segue arquitetura em camadas:

```
model -> repository -> service -> handler -> route
```

Cada camada tem uma responsabilidade única e depende apenas da camada imediatamente abaixo (com interfaces definidas no consumidor: interfaces de repositório em `services/` e interfaces de serviço em cada pacote de `handlers/`).

### Tratamento de Erros

- Services retornam **sentinel errors** (ex: `apperrors.ErrNotFound`, `apperrors.ErrConflict`) definidos em `internal/apperrors/`
- Erros de pipeline ficam em `internal/pipeline/errors.go` (ex: `ErrFastQC`, `ErrCorruptedInput`)
- Handlers mapeiam erros via `internal/handlers/handlererrors/` usando `errors.Is()` para códigos de status HTTP apropriados
- Erros de análise são traduzidos por idioma via `errorMessageTranslations` em `internal/presenters/analysis.go`

### Validação

- **Validação de entrada**: [go-playground/validator](https://github.com/go-playground/validator) via struct tags
- **Sanitização**: [go-sanitize](https://github.com/mrz1836/go-sanitize) para limpeza de entrada do usuário

### Formato de Resposta

Todas as respostas utilizam o struct `responses.APIResponse`:

```go
type APIResponse struct {
    Error   string `json:"error,omitempty"`
    Message string `json:"message,omitempty"`
    Data    any    `json:"data,omitempty"`
}
```

O campo `Message` utiliza IDs de mensagens do sistema de i18n.

### Internacionalização (i18n)

- Biblioteca: [go-i18n](https://github.com/nicksnyder/go-i18n)
- Idiomas suportados: `pt-BR`, `en-US`, `es-ES`
- Detecção via header `Accept-Language`
- Idioma padrão: `en-US`

## Middlewares

| Middleware | Descrição |
| --- | --- |
| `RequestIDMiddleware` | Gera um ID de correlação (UUID) por requisição, retorna no header `X-Request-ID` e injeta no contexto |
| `AuthMiddleware` | Valida JWT de cookies e injeta o usuário e o `user_id` no contexto (para correlação de logs) |
| `AdminMiddleware` | Verifica se o usuário autenticado tem papel de administrador |
| `LoggerMiddleware` | Registra detalhes da requisição (incluindo `request_id`) no console e em arquivo |
| `I18nMiddleware` | Detecta o idioma pelo header `Accept-Language` e injeta o localizer no contexto |
| `OriginCheckMiddleware` | Bloqueia métodos mutantes com `Origin` diferente do frontend permitido (403) |
| `RateLimitPerMinute` | Limite de taxa por rota, por IP (429): `register` 3/min, `login` 5/min, `forgot-password`/`reset-password` 3/min, `contact` 5/min |
| `AuditMiddleware` | Monta o input de auditoria, captura o status HTTP real e o usuário após o handler e persiste assincronamente os eventos marcados |

## Logs

- **Destino**: arquivos JSON em `./logs/` (`api.log`, `worker-email.log`, `worker-analysis.log`), com rotação automática (50 MB, 30 backups comprimidos)
- **Nível**: controlado por `LOG_LEVEL` (`debug | info | warn | error`, padrão `info`)
- **Console**: em ambiente dev, as requisições também são logadas no stdout

### Correlação de transações

Cada requisição recebe um `request_id` (UUID), retornado no header de resposta `X-Request-ID` e incluído em **todas** as linhas de log daquela transação — na API e nos services chamados por ela. Tasks assíncronas usam o task ID do asynq no mesmo campo.

| Campo | Descrição |
| --- | --- |
| `request_id` | Correlação: presente em todas as linhas da mesma requisição/task |
| `user_id` | Usuário autenticado — presente na linha do request e em todas as linhas de service da transação |
| `sample_id`, `analysis_id`, `ticket_id` | Entidade alvo da operação |
| `service`, `func`, `error_type` | Onde e o que falhou |

### Níveis de log

- `ERROR`: falha inesperada do sistema (banco indisponível, erro de pipeline, etc.)
- `WARN`: resultado esperado de negócio (senha errada, registro não encontrado, acesso não autorizado)

### Debug na prática

Para investigar o erro reportado por um usuário, filtre pelas linhas dele e agrupe por transação:

```bash
# Todas as transações do usuário
grep '"user_id":"<id>"' logs/api.log | jq -r '.request_id' | sort -u

# Todas as linhas de uma transação específica
grep '<request_id>' logs/api.log

# Histórico completo de uma amostra
grep '"sample_id":"<id>"' logs/api.log
```

O header `X-Request-ID` está presente em toda resposta — o frontend pode exibi-lo junto de erros para que o suporte localize a transação exata nos logs.

## Banco de Dados

- **Produção**: PostgreSQL `>= 18`
- **Testes**: PostgreSQL em container ([Testcontainers](https://golang.testcontainers.org/); requer Docker)
- **Acesso a dados**: [sqlc](https://sqlc.dev/) + [pgx/v5](https://github.com/jackc/pgx). As queries ficam em `internal/queries/*.sql` e o código Go é gerado em `internal/sqlc` (`sqlc generate`)
- **Migrations**: [Goose](https://github.com/pressly/goose), em `internal/migrations/*.sql` (embutidas no binário e aplicadas automaticamente na inicialização da API). Toda mudança de schema exige uma nova migration e, se alterar queries ou colunas, a regeneração do sqlc
- **Seed**: dados iniciais carregados automaticamente a partir de arquivos JSON no diretório `jsons/` na inicialização (somente se a tabela estiver vazia)

### Models

User, Country, Origin, Sequencer, SampleSource, Laboratory, Microorganism, HealthService, Sample, Analysis, Ticket, PasswordReset, EmailUpdateRequest, Audit

## Workers Assíncronos

- **Fila de tarefas**: [Redis](https://redis.io/) com [Asynq](https://github.com/hibiken/asynq)
- **Containers**: workers rodam em containers separados via Docker Compose

### Workers Disponíveis

| Worker | Descrição |
| --- | --- |
| `worker-email` | Envia emails de forma assíncrona (ativação de conta, redefinição de senha, atualização de email) |
| `worker-analysis` | Executa o pipeline bioinformático nas amostras |

### Ferramentas do Pipeline de Análise

FastQC, Unicycler, SPAdes, Bakta, CheckM2, Kraken2, FastANI, ABRicate, MLST, BLAST

### Filtros de resultado do ABRicate

O ABRicate (v1.4.0) roda com os padrões dele (identidade ≥ 80%, cobertura ≥ 80%). Em seguida, o pipeline aplica em Go os limites da tabela abaixo.

| Banco | Cobertura | Identidade | Base |
| --- | --- | --- | --- |
| ResFinder | ≥ 90% | ≥ 90% | Critério do CABGen, mais restritivo que o padrão do ResFinder CLI (cobertura 60%, identidade 80%), para reduzir fragmentos e falsos positivos |
| VFDB | ≥ 80% | ≥ 80% | Padrões do Abricate (`--mincov 80 --minid 80`), apenas re-confirma em Go |
| PlasmidFinder | ≥ 80% | ≥ 90% | Identidade 90% é o padrão do script `plasmidfinder.py` (confirmado no `add_argument`); cobertura segue o piso do ABRicate (80/80) — o script permitiria 60% |

**Nota**: genes `Van*` são mantidos independente dos limites da tabela, desde que passem o piso de 80/80 do ABRicate.

**Referências:**

- [Seemann T. Abricate: mass screening of contigs for antimicrobial and virulence genes](https://github.com/tseemann/abricate) — limiares 80/80 (`abricate --help`, v1.4.0)
- Bortolaia V, et al. ResFinder 4.0 for predictions of phenotypes from genotypes. J Antimicrob Chemother. 2020;75(12):3491-3500. [doi:10.1093/jac/dkaa345](https://doi.org/10.1093/jac/dkaa345) — banco/ferramenta ResFinder
- Zankari E, et al. Identification of acquired antimicrobial resistance genes. J Antimicrob Chemother. 2012;67(11):2640-4. [doi:10.1093/jac/dks261](https://doi.org/10.1093/jac/dks261) — referência histórica
- Liu B, et al. VFDB 2022: a general classification scheme for bacterial virulence factors. Nucleic Acids Res. 2022;50(D1):D912-D917. ([PMC8728188](https://pmc.ncbi.nlm.nih.gov/articles/PMC8728188/); [VFDB](http://www.mgc.ac.cn/VFs/)) — banco
- Carattoli A, et al. In Silico Detection and Typing of Plasmids using PlasmidFinder and Plasmid Multilocus Sequence Typing. Antimicrob Agents Chemother. 2014;58(7):3895-903. [doi:10.1128/AAC.02412-14](https://doi.org/10.1128/AAC.02412-14) — método/banco PlasmidFinder
- [CGE ResFinder (CLI)](https://github.com/genomicepidemiology/resfinder) — padrões 80/60
- [CGE PlasmidFinder](https://github.com/genomicepidemiology/plasmidfinder) — parâmetros -l/-t (padrões do script `plasmidfinder.py`: cobertura 60%, identidade 90%)

### Tipos de Análise

A plataforma suporta três tipos de análise, cada um com requisitos de entrada diferentes:

| Tipo | Descrição | Arquivos de Entrada |
| --- | --- | --- |
| `FASTQC` | Controle de qualidade dos reads brutos | FastQ (R1 + R2) |
| `GENOME` | Pipeline completo de genômica | FastQ (R1 + R2) **ou** FASTA |
| `COMPLETE` | FastQC + Genômica completo | FastQ (R1 + R2) |

**Suporte a FASTA-only:** O tipo `GENOME` aceita tanto pares de reads FastQ quanto arquivos FASTA já montados. Quando apenas o FASTA é fornecido, o Unicycler é pulado e o arquivo é utilizado diretamente para as etapas subsequentes (Bakta, CheckM2, Kraken2, ABRicate, etc.).

### Docker Compose

Os workers rodam em containers separados junto com a API. Veja `docker-compose.yaml` para a configuração completa.
