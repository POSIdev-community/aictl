# aictl — Architecture Guide for Agents

**aictl** (Application Inspector ConTroL) — CLI для управления PT Application Inspector. Проект построен на **hexagonal architecture** с ручным DI. Архитектурные границы проверяются `go-arch-lint check` по всему репозиторию (`.go-arch-lint.yml`, `workdir: .`).

План устранения известного долга: [`doc/adr/0003-architecture-and-cli-refactoring.md`](doc/adr/0003-architecture-and-cli-refactoring.md).

## Обязательно перед имплементацией

Агенты **должны задать уточняющие вопросы и дождаться ответа**, прежде чем писать или менять код, если выполняется хотя бы одно из условий:

- scope задачи неоднозначен (что именно делать / чего не делать);
- есть несколько разумных вариантов реализации;
- затрагиваются API-контракты, version gates, store/upload, exit codes или поведение CLI;
- пользователь перечислил несколько gaps — нужно подтвердить приоритет и исключения;
- предыдущий ответ пользователя ограничил scope («не нужно X») — не расширять работу без явного согласия.

Исключение: пользователь явно и однозначно сказал «сделай X» по уже согласованному узкому изменению (например, точечный багфикс с очевидным патчем). Даже тогда не трогать соседние области без спроса.

Сначала: коротко перечислить план и открытые вопросы → дождаться ответа → только потом код.

## Слои и поток данных

```mermaid
flowchart TB
    cmd["cmd/run"] --> app["internal/application"]
    app --> di["internal/di"]
    di --> presenter["internal/presenter"]
    di --> core["internal/core/usecase"]
    di --> adapter["internal/adapter"]

    presenter -->|Execute| core
    core -->|ports: AI, CLI, Config| adapter
    core --> domain["internal/core/domain"]
    core --> apperror["internal/core/apperror"]
    adapter --> domain
    adapter --> apperror
    adapter --> pkgClientai["pkg/clientai (OpenAPI codegen)"]
    adapter --> pkgLib["pkg/logger, gitignore, …"]
    app -->|exit codes| apperror
    app -->|exit codes| domain
```

Типичный путь команды:

1. `cmd/run/main.go` — signal context, `application.NewApplication()`, `Run()`.
2. `internal/application/application.go` — загрузка context config, `di.InitializeCmd()`, cobra `ExecuteContext`, маппинг exit code в `exitcode.go`.
3. `internal/presenter/*` — cobra-команды: флаги, `PersistentPreRunE` (logger, overlay флагов на config), вызов use case.
4. `internal/core/usecase/*` — бизнес-логика; зависит только от **локальных port-интерфейсов**, domain и при необходимости `apperror`.
5. `internal/adapter/*` — реализация портов: HTTP к AI-серверу, YAML context, stdout/stderr.

Presenter **не** импортирует adapter напрямую — только use case через интерфейс в конструкторе cobra-команды. Presenter также **не** импортирует `apperror` (arch-lint).

## Структура каталогов

| Путь | Назначение |
|------|------------|
| `cmd/run/` | Точка входа |
| `cmd/doc/` | Генерация markdown-документации команд |
| `internal/application/` | Composition root: bootstrap, exit codes (`exitcode.go`) |
| `internal/di/` | Ручной wiring: adapters → use cases → presenters (`check`, `context`, `create`, `delete`, `get`, `scan`, `set`, `update`) |
| `internal/presenter/` | Cobra CLI: `check`, `context` (`ctx`), `create`, `delete`, `get`, `scan`, `set`, `update` |
| `internal/core/usecase/` | Use cases (по одному пакету на команду/сценарий); helpers в `usecase/.utils/` |
| `internal/core/domain/` | Domain models, validation; **без** зависимостей от `pkg/` и `apperror` |
| `internal/core/apperror/` | Типизированные API/сеть/fail ошибки (не domain) |
| `internal/adapter/ai/` | Фасад AI + выбор клиента по версии сервера |
| `internal/adapter/ai/common/` | Shared: `BaseClient`, TLS/HTTP transport, JWT retry, `ClientAi`, init helpers, upload/filters/license |
| `internal/adapter/ai/{v5_x,v6_0,v6_1,v6_3,v6_4,v6_5}/` | Маппинг domain ↔ OpenAPI types (значительное дублирование) |
| `internal/adapter/ai/client/` | **Leftover** (не shared-слой); не класть новый код сюда — в `common/` |
| `internal/adapter/cli/` | Вывод в терминал, подтверждения |
| `internal/adapter/config/` | Чтение/запись `context.yaml` |
| `pkg/clientai/{v5_x,v6_0,v6_1,v6_3,v6_4,v6_5}/` | **Только** OpenAPI codegen (`backend.gen.go`, `swagger.yaml`) |
| `pkg/logger/`, `pkg/fshelper/`, `pkg/gitignore/`, `pkg/version/`, `pkg/metric/` | Утилиты без зависимостей от `internal/` |
| `tests/e2e/`, `tests/integration/` | Внешние/интеграционные тесты (e2e — build tag `e2e`) |

## Правила зависимостей (go-arch-lint)

Компоненты и разрешённые зависимости (см. `.go-arch-lint.yml`):

| Компонент | Может зависеть от |
|-----------|-------------------|
| `domain` | только `domain` |
| `apperror` | только `apperror` |
| `core` (use cases) | `apperror`, `core`, `domain`, `pkg_lib` |
| `presenter` | `core`, `presenter`, `domain`, `pkg_lib` |
| `adapter` | `adapter`, `apperror`, `domain`, `pkg_clientai`, `pkg_lib` |
| `di` | `adapter`, `application`, `core`, `di`, `presenter`, `domain`, `pkg_clientai`, `pkg_lib` |
| `application` | `adapter`, `application`, `apperror`, `core`, `di`, `presenter`, `domain`, `pkg_lib` |
| `cmd` | `application`, `pkg_lib` |
| `pkg_clientai` | только `pkg_clientai` |
| `pkg_lib` | только `pkg_lib` (`logger`, `fshelper`, `gitignore`, `metric`, `version`) |
| `tests` | `tests`, `adapter`, `apperror`, `core`, `domain`, `pkg_lib` |

**Критично для агентов:**

- Use cases и domain **не импортируют** `pkg/clientai` — маппинг API только в `internal/adapter/ai/`.
- `pkg/` не импортирует `internal/`.
- Validation errors живут в `internal/core/domain/validation/`; domain **не** зависит от `apperror`.
- Сетевые/API/fail ошибки — в `internal/core/apperror/`; маппинг в exit codes — **только** в `internal/application/exitcode.go`.

Перед PR: `go-arch-lint check`, `golangci-lint run`, `go test ./...`.

## Ports (интерфейсы use case)

Каждый use case объявляет **свои** минимальные интерфейсы `AI`, `CLI`, иногда `Config` — осознанный ISP. Mockery генерирует моки рядом с исходником (`{file}_mock.go`); в `.mockery.yml` перечислены пакеты с тестами (~9 пакетов).

Пример (`get/healthcheck`):

```go
type AI interface {
    GetHealthcheck(ctx context.Context) (bool, error)
}
type CLI interface {
    ReturnText(ctx context.Context, text string)
}
```

`internal/adapter/ai.Adapter` делегирует в `activeClient`; тип `ClientAi` объявлен в `common/client_ai.go` (~47 методов). Формальной связи между `ClientAi` и портами use case **нет** — compile-time проверка только через DI.

### AI session

The inner use case does not open or close the AI session.

DI wraps the use case that the presenter calls. The wrapper is `internal/core/usecase/session`.

The wrapper does these steps in this sequence:
1. Call `InitializeWithRetry`.
2. Call `Execute`.
3. Call `Signout`.

If `Signout` fails, aictl writes the error to the log. The command result does not change.

The presenter gets one use case interface. The presenter does not use the wrapper name.

`update sources` uses one composite use case. The composite can call inner `sources` and, if necessary, inner `languages`. DI wraps the composite one time. The inner use cases do not call `Initialize` or `Signout`.

### Signout on the server

On AIE 6.3 or later, `GET /api/auth/signout` closes only the current JWT session.

On AIE before 6.3, `GET /api/auth/signout` closes all JWT sessions of the access token. The server can complete this close after the HTTP response. A new sign-in that starts immediately can get a JWT that the server then makes invalid.

### Initialize, InitializeWithRetry, and Signout

| Method | Behavior |
|--------|----------|
| `Initialize` | Probe the server version with clients `v6_5`, then `v6_4`, and so on, until one client reads `/api/versions/package/current`. Then select the client for that version. If a probe cannot read the version, call `Signout` and `BaseClient.Reset()`, then try the next client. If the probe client does not match the version: on AIE 6.3 or later, call `Signout` and `Reset`; on AIE before 6.3, call `Reset` only. Then connect the matching client. If the probe client matches the version, keep that client. Do not sign in again. Then check the license. |
| `InitializeWithRetry` | Call `Initialize`. If the error is `Authentication error`, call `Signout` and try again. Do this for a maximum of 8 attempts. Wait 200 ms between attempts. After a successful `Initialize`, call `AddJwtRetry()` on the active client. |
| `Signout` | Call `GET /api/auth/signout` with `jwtClient`. Then call `Reset()`. The `Signout` HTTP call has a timeout of 10 s. On AIE before 6.3, wait until a new sign-in can read the version. |

### Wait after Signout on AIE before 6.3

This wait is not a fixed sleep. The maximum wait is 10 s.

Do these steps until the wait is successful or the 10 s timeout occurs:
1. Sign in with the client for the known server version.
2. Call `GetVersion`.
3. Wait 150 ms.
4. Call `GetVersion` again.
5. If both `GetVersion` calls succeed, call `Reset()` and stop the wait. Do not call `Signout` for this check session. A second `Signout` starts the server close again.
6. If a step fails, call `Reset()`, wait 100 ms, and try again.

If the timeout occurs, aictl writes the error to the log. The command result does not change.

## AI adapter: versioning 5.x / 6.0 / 6.1–6.2 / 6.3 / 6.4 / 6.5+

```mermaid
flowchart LR
    init["Adapter.Initialize"] --> probe["probe v6_5 then v6_4 ..."]
    probe -->|"GetVersion failed"| signoutProbe["Signout + Reset, next probe"]
    signoutProbe --> probe
    probe -->|"version known"| pick["client for version range"]
    pick -->|"probe already matches"| keep["keep probe client"]
    pick -->|"other client, AIE >= 6.3"| reauth["Signout + Reset + Initialize target"]
    pick -->|"other client, AIE < 6.3"| reauthLocal["Reset + Initialize target"]
    keep --> license["CheckLicense"]
    reauth --> license
    reauthLocal --> license
```

- The supported range is **5.0.0 ≤ ver < 7.0.0**.
- Probe the version in this sequence: **6.5+** (`v6_5`) → **6.4.x** (`v6_4`) → **6.3.x** (`v6_3`) → **6.1–6.2** (`v6_1`) → **6.0.x** (`v6_0`) → **5.x** (`v5_x`). Try the next client only if the previous client cannot read the version. After a successful `GetVersion`, select the client for the version range. If that client is not the probe client: on AIE 6.3 or later, call `Signout` and `Reset`; on AIE before 6.3, call `Reset` only. Then call `Initialize` on the matching client.
- The ranges are: `v6_0` → `[6.0.0, 6.1.0)`, `v6_1` → `[6.1.0, 6.3.0)`, `v6_3` → `[6.3.0, 6.4.0)`, `v6_4` → `[6.4.0, 6.5.0)`, `v6_5` → `[6.5.0, 7.0.0)`.
- Все клиенты делят один `common.BaseClient` (JWT, HTTP). **Параллельное использование двух клиентов невозможно** — shared mutable state.
- Ручной маппинг: `internal/adapter/ai/v*/client.go` (~1250–1400 строк каждый, сильное дублирование).
- Codegen: `pkg/clientai/v*/` — `go generate` в `gen.go`.
- **Store (AIE ≥ 6.4, `v6_4`/`v6_5`):** aictl использует sync/deprecated ручки (`StoreCreateBranchFromArchive`, `StoreUploadBranchSources`), как в 6.3. Async `start*` из `doc/store.md` **намеренно не подключать**, пока не будет отдельной задачи.
- **Project settings (AIE ≥ 6.4, `v6_4`):** whitebox `searchForRaceConditionsEnabled` / `asintEnabled`; `asintSettings.useNaira`; `automatedAiTriageEnabled` / `automatedAiTriageMinSeverity`. aiproj **1.12** (target для AIE ≥ 6.4 и < 6.5): модули `RaceConditionDetection` / `Asint`, поля `AutomatedAiTriage` / `AutomatedAiTriageMinSeverity` → API `automatedAiTriageEnabled` / `automatedAiTriageMinSeverity`, `AsintSettings.UseNaira` → API `asintSettings.useNaira` (если в aiproj нет при `set` — zero-value / `false`).
- **Project settings (AIE ≥ 6.5, `v6_5`):** всё из 6.4 плюс whitebox `useWeaknessDetection`; язык `Perl`; `json-v2` report → `Json`. aiproj **1.13** (target для AIE ≥ 6.5): `UseWeaknessDetection`, `Perl`. License: `aiAssistantAuto` мапится в domain (без gate). `get scans` / `get scan statistic` показывают `FullScanReason` / `ImportKind`.

При правках scan/settings/report — проверять **все шесть** адаптеров или выносить shared helpers в **`internal/adapter/ai/common/`** (не в `client/`).

**TLS:** `common/tls.go` — clone `http.DefaultTransport` (сохраняет HTTP/2), `--cacert` vs `--tls-skip` mutually exclusive; CA PEM **дописывается** к system roots.

**SBOM (AIE ≥ 6.3, `v6_3`/`v6_4`):** `create sbom-project --file`, `update sbom`, `scan sbom`; type guards на source-only командах; `get projects` колонка `TYPE` (`source`/`sbom`). Канонический старт source-скана: `scan branch` / `scan project` (`scan start *` obsolete, ещё в CLI для совместимости).

**SCA feeds (AIE ≥ 6.3, `v6_3`/`v6_4`):** `get sca-feeds` (list / download by version), `update sca-feeds <zip> --version <ver>` (upload), `update sca-feeds rollback` (confirm / `-y`; stdout = новая version). Upload: `POST /api/packages/sca_feeds` (multipart + MD5). На младших версиях — `SCA feeds is supported starting from AIE 6.3`.

**License on scan start:** после `IsValid` на Initialize лицензия кэшируется; перед `scan branch` / `scan project` / `scan sbom` сверяются project settings — нелицензированные языки hard-fail (кроме sbom), SCA/Components/MOLOT soft-disable с persist + warn на stderr.

## DI (composition root)

`internal/di/container.go` — точка сборки; wiring по файлам:

- `adapters.go` — `config.Adapter`, `cli.Adapter`, `ai.Adapter`
- `check.go`, `context.go`, `create.go`, `delete.go`, `get.go`, `scan.go`, `set.go`, `update.go`

Паттерн в каждом `build*Cmd`:

```go
uc, err := someUseCase.NewUseCase(a.ai, a.cli, a.cfg)
cmd := presenter.NewSomeCmd(uc)
```

**Дублирование bootstrap:** `application.NewApplication()` загружает config через `adapter/config` до DI; в `di/adapters.go` создаётся ещё один `configAdapter` для `ctx`-команд. Известный нюанс — не объединять без явной задачи (ADR-0003 фаза 5).

## Config и context

- Domain model: `internal/core/domain/config/` — URI, token, TLS skip, CA cert path (`--cacert`), project/branch UUID.
- Persistence: `~/.config/aictl/context.yaml` (через `adapter/config`).
- CLI: команда **`ctx`** (пакет presenter — `context`).
- Overlay: `-u/--uri`, `-t/--token`, `--tls-skip`, `--cacert` на connection-командах через `presenter/.utils/cmd.go` → `UpdateConnectionConfig` + `cfg.Validate()`. `--cacert` и `--tls-skip` взаимоисключающие; сброс CA — `ctx unset --cacert`.
- Ошибки чтения/unmarshal `context.yaml` сейчас **молча** возвращают пустой config (`// TODO add log`) — техдолг ADR-0003.

## Обработка ошибок и exit codes

Единая точка маппинга: `internal/application/exitcode.go`.

| Категория | Типы | Exit code |
|-----------|------|-----------|
| Validation | `domain/validation.*` | **1** |
| Fail flags / сценарий | `apperror.FailError`, `EmptyResponseError` | **1** |
| API / auth / not found / server | `AuthenticationError`, `AuthorizationError`, `BadRequest*`, `NotFound*`, `ServerResponseError`, `UnknownResponseError`, `*ApiErrorModel*` | **2** |
| Прочее | нераспознанные / domain sentinels без `%w` / plain `fmt.Errorf` | **-1** |

Use cases оборачивают через `fmt.Errorf("…: %w", err)` — для `errors.As` важна цепочка `%w` (не `%s` / `%v` для typed errors).

Validation types: `Error`, `FieldError`, `RequiredError`, `InvalidError`, `MessageError`.

**Известный долг:** часть version-gate / presenter validation (например label) и stubs с `fmt.Errorf("%s", const)` попадают в **-1** вместо **1**. При новых ошибках — сразу `validation` или `%w` на sentinel/`apperror`.

## Presenter conventions

- Каждая команда: struct с `*cobra.Command`, конструктор `New*Cmd(useCase)`.
- Use case — **локальный интерфейс** с `Execute(ctx, …)`.
- Connection-команды: `_utils.AddConnectionPersistentFlags`, `_utils.ChainRunE(_utils.UpdateConfig(cfg), …)`.
- Offline: `check aiproj` — без connection flags.
- Root: `PersistentPreRunE: _utils.InitializeLogger` — logger в context (`pkg/logger`).
- При ошибке use case: `cmd.SilenceUsage = true`, wrap с именем команды.
- Helpers: `presenter/.utils/` (имя с точкой — историческое).

### CLI semantics (важно для UX)

| Группа | Смысл |
|--------|--------|
| `set project settings` | **Полная замена** из zero-value + overlay aiproj: `/settings` (+ preferred agents), `/blackBoxSettings`, `/analysisRules`. Поля, которых нет в aiproj, уходят zero-value и затирают серверные. Исключение (AIE ≥ 6.0): `Priority` / preferred agents сохраняются с текущего проекта (в aiproj их нет). `UseSecurityPolicies` → policy-check. `DependenciesPath` (Go/Php/JS/…) в `/settings` **не** мапится — поле для агента сканирования, когда aiproj передаётся вместе с сорсами |
| `set project policies/exclusions` | **Полная замена** ресурса (JSON / text) |
| `set project policy-check` / `get project policy-check` | Галочка `checkSecurityPoliciesAccordance` (true/false) |
| `update project settings` | **Patch** только допустимых полей: priority / preferred agents (AIE ≥ 6.0). **Не** трогает BlackBox и analysis rules |
| `update project languages` | Пересчёт языков на сервере |
| `update sources` / `update sbom` / `update sca-feeds` | Загрузка артефактов; `update sources --update-languages` — upload + пересчёт языков |
| `update sca-feeds rollback` | Откат current SCA feeds (predecessor выбирает сервер) |
| `get sca-feeds` / `get sca-feeds <version>` | Список / скачивание SCA feeds |
| `scan branch` / `scan project` / `scan sbom` | Канонический старт скана |
| `scan start *` | Deprecated: скрыт из completion/help родителя, в `doc/gen` и `doc/aictl.md` остаётся; при вызове — warning |

### AI adapter: запись project settings

На сервере три отдельных ресурса. В `common.ClientAi` / `Adapter` им соответствуют разные методы — **не** смешивать callers:

| Метод | HTTP | Кто вызывает |
|--------|------|----------------|
| `ApplyProjectSettings` | resolve PM groups → `/settings` (+ preferred agents) → `/blackBoxSettings` → `/analysisRules` | `set project settings` (полная замена из aiproj) |
| `SetProjectSettings` | только `/settings` (+ preferred agents на AIE ≥ 6.0) | `update project settings`; перед scan start — license soft-disable (выключить нелицензированные модули и сохранить) |
| `SetProjectBlackBoxSettings` | `/blackBoxSettings` | при необходимости отдельно; входит в `Apply` |
| `SetProjectAnalysisRules` | `/analysisRules` | при необходимости отдельно; входит в `Apply` |

`UpdateProjectLanguages` пишет только core settings (+ preferred agents), без BB/analysis rules.

## Тестирование

Покрытие заметно шире ранних оценок: порядка **~90+** `*_test.go` под `internal/` плюс `tests/e2e` и `tests/integration`. Моки Mockery (~9) используются в соответствующих пакетах.

Ориентиры:

- `internal/adapter/ai/client_test.go`, `common/init_test.go` — version bounds / init (6.5→6.4→…);
- `internal/adapter/ai/common/tls_test.go` — TLS / HTTP/2 / cacert;
- `internal/application/exitcode_*.go` — exit mapping;
- use case / presenter tests по критичным командам;
- e2e: `tests/e2e` (build tag `e2e`, внешние стенды).

При добавлении тестов — приоритет: init 6.5→6.4→6.3→6.1→6.0→5x, exit codes, scan/license, новые version gates. e2e: стенд `"6.5"` + fixture `aiproj-1.13.json`; integration: JWT/`GetScanStatistic`/`License`; project settings Apply/Set — `TestSetProjectSettings_V6x` на всех клиентах 6.x (`v6_0`…`v6_5`).

## Рекомендации при изменениях

1. **Новая команда:** domain (если нужны типы) → use case с локальными ports (без `Initialize`/`Signout`) → presenter cobra → wiring в `internal/di/*.go` с `session.Wrap*` (+ `check.go` для offline).
2. **Новый AI-метод:** `common.ClientAi` + `Adapter` delegate → реализовать в **шести** `v5_x` / `v6_0` / `v6_1` / `v6_3` / `v6_4` / `v6_5` (или stub с typed unsupported) → port use case.
3. **OpenAPI изменился:** обновить `swagger.yaml`, `go generate` в `pkg/clientai/v*/`, затем adapter mapping.
4. **Не нарушать arch-lint:** use case не импортирует adapter или `pkg/clientai`.
5. **Shared logic 5x/6.0/6.1/6.x:** выносить в **`internal/adapter/ai/common/`** — главный источник регрессий при дублировании.
6. **Exit codes:** validation / fail → `exitcode.go` через typed errors; API → `apperror`; не глотать identity через `fmt.Errorf("%s", err)`.
7. **Init:** The DI session wrapper opens the AI session. When the inner use case starts, the client is already connected. Do not call `Initialize` from the inner use case.

## CI

GitHub Actions: `arch-lint`, `golangci-lint`, `test`, `check-doc` (генерация `doc/gen/`).

Optional local setup: root `devenv.nix` / `.envrc` — **not a team standard yet**; use only if already adopted. Do not require devenv for contributors. `go.work` может ссылаться на соседние модули локально — не коммитить чужие пути как обязательные.

## Документация

- `doc/aictl.md` — пользовательский гайд (обзор, установка, коды выхода, команды)
- `doc/gen/` — автоген markdown по cobra (`task doc` / `check-doc`)
- `doc/migration/` — миграция с aisa / ptai-cli-plugin
- `doc/adr/` — ADR (в т.ч. 0004 — set vs update project settings / Apply vs Set)
- `AGENTS.md` — этот файл (для агентов и контрибьюторов)
