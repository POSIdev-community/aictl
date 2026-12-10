# set vs update project settings

- **Задача:** ASL2-6900 / ASL2-6963 / ASINT-5531…5534 (маппинг aiproj → server settings)
- **Статус:** РЕШЕН

## Цель

Зафиксировать контракт команд и разделение write-API адаптера, чтобы полная замена из aiproj не смешивалась с патчем отдельных полей.

## Проблема

На сервере AIE настройки проекта живут в разных ресурсах (`/settings`, `/blackBoxSettings`, `/analysisRules`). Одна общая ручка `SetProjectSettings`, которая писала все три, ломала callers патча (`update project settings`, license soft-disable): GET не читает BB/analysis rules → PUT затирал их zero-value.

## Решение

### CLI

| Команда | Семантика |
|---------|-----------|
| `aictl set project settings` | **Полная замена**: база = zero-value `ScanSettings`, поверх — overlay aiproj, затем `Apply`. Поля, которых нет в файле, уходят zero-value и затирают серверные. На AIE ≥ 6.0 `Priority` / preferred agents берутся с текущего проекта (в aiproj их нет). |
| `aictl update project settings` | **Patch** только допустимых полей: priority / preferred agents (AIE ≥ 6.0). BlackBox и analysis rules не трогает. |

`DependenciesPath` в языковых блоках aiproj (Go/Php/JS/…) **не** пишется в API `/settings`: это поле агента сканирования, когда aiproj идёт вместе с сорсами.

### Adapter (`common.ClientAi`)

| Метод | Что пишет | Caller |
|-------|-----------|--------|
| `ApplyProjectSettings` | PM resolve → `/settings` (+ preferred agents) → `/blackBoxSettings` → `/analysisRules` | `set project settings` |
| `SetProjectSettings` | только `/settings` (+ preferred agents) | `update project settings`, license, scan start |
| `SetProjectBlackBoxSettings` | `/blackBoxSettings` | входит в `Apply` |
| `SetProjectAnalysisRules` | `/analysisRules` | входит в `Apply` |

## Вывод

`set` = Apply (full). `update` = Set (patch core only). Не возвращать BB/analysis rules в `SetProjectSettings`.

См. также: `AGENTS.md` (CLI semantics / AI adapter запись), `doc/aictl.md`.
