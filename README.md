[![Go Reference](https://pkg.go.dev/badge/github.com/disgoorg/oteldisgo.svg)](https://pkg.go.dev/github.com/disgoorg/oteldisgo)
[![Go Report](https://goreportcard.com/badge/github.com/disgoorg/oteldisgo)](https://goreportcard.com/report/github.com/disgoorg/oteldisgo)
[![Go Version](https://img.shields.io/github/go-mod/go-version/disgoorg/oteldisgo)](https://golang.org/doc/devel/release.html)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://github.com/disgoorg/oteldisgo/blob/master/LICENSE)
[![Otel DisGo Version](https://img.shields.io/github/v/tag/disgoorg/oteldisgo?label=release)](https://github.com/disgoorg/oteldisgo/releases/latest)
[![DisGo Discord](https://discord.com/api/guilds/817327181659111454/widget.png)](https://discord.gg/TewhTfDpvW)

# OtelDisGo

OtelDisGo is a [DisGo](https://github.com/disgoorg/disgo) handler middleware for [OpenTelemetry](https://opentelemetry.io/). It provides a simple way to trace your DisGo commands.

## Summary

1. [Getting Started](#getting-started)
2. [Documentation](#documentation)
3. [Troubleshooting](#troubleshooting)
4. [Contributing](#contributing)
5. [License](#license)

## Getting Started

### Installing

```sh
$ go get github.com/disgoorg/oteldisgo
```

### Usage

Check https://opentelemetry.io/docs/languages/go/getting-started/ for more information on how to set up OpenTelemetry.

```go
package main

import (
	"github.com/disgoorg/disgo/handler"
	"github.com/disgoorg/oteldisgo"
)

func main() {
	r := handler.New()
	r.Use(oteldisgo.Middleware())
	// handle commands as usual here
}
```

### OTEL Tracing

OtelDisGo provides the following span attributes:

1. For All:
   - `discord.interaction.type` - The type of the interaction (`ping`, `application_command`, `component`, `autocomplete`, `modal_submit`, `unknown`)
   - `discord.interaction.id` - The id of the interaction
   - `discord.interaction.application.id` - The id of the application
   - `discord.interaction.user.id` - The id of the user (if applicable, only when `WithUserIDs(true)` is set)
   - `discord.interaction.channel.id` - The id of the channel
   - `discord.interaction.guild.id` - The id of the guild (if applicable)
   - `discord.interaction.created_at` - The time the interaction was created (RFC 3339 UTC)
2. Application Command Interaction
    - `discord.interaction.command.id` - The id of the command
    - `discord.interaction.command.name` - The name of the command
    - `discord.interaction.command.guild.id` - The guild id of the command (if applicable)
   1. Slash Command Interaction
      - `discord.interaction.command.subcommand` - The subcommand of the command
      - `discord.interaction.command.subcommand_group` - The subcommand group of the command
      - `discord.interaction.command.path` - The full path of the command
   2. User Command Interaction
      - `discord.interaction.command.user.id` - The id of the target user (only when `WithUserIDs(true)` is set)
   3. Message Command Interaction
      - `discord.interaction.command.message.id` - The id of the target message
3. AutoComplete Interaction
    - `discord.interaction.command.id` - The id of the command
    - `discord.interaction.command.name` - The name of the command
    - `discord.interaction.command.subcommand` - The subcommand of the command
    - `discord.interaction.command.subcommand_group` - The subcommand group of the command
    - `discord.interaction.command.path` - The full path of the command
    - `discord.interaction.command.guild.id` - The guild id of the command (if applicable)
4. Component Interaction
    - `discord.interaction.component.type` - The type of the component (snake_case, e.g. `button`, `string_select_menu`, `menu_action_item`)
    - `discord.interaction.component.custom_id` - The custom id of the component
5. Modal Interaction
    - `discord.interaction.modal.custom_id` - The custom id of the modal

### OTEL Metrics

OtelDisGo records the following metrics:

1. Instruments:
   - `discord.interaction.duration` (`Float64Histogram`, unit `s`) - Duration of Discord interaction handling (its count tracks total interactions)
   - `discord.interaction.active` (`Int64UpDownCounter`, unit `{interaction}`) - Number of currently active Discord interactions being handled
2. Metric Attributes:
   - `discord.interaction.type` - The type of the interaction (on all metrics)
   - `discord.interaction.name` - The formatted span name, using `WithSpanNameFormatter` if configured (on `duration`)
   - `error.type` - The error type name when an error or panic occurs (on `duration`)

> **Cardinality:** OpenTelemetry Go `sdk/metric` v1.44.0+ enforces a default limit of 2000 unique series per instrument and aggregates extra series under `otel.metric.overflow=true`. Keep custom `WithSpanNameFormatter` output low cardinality, or tune the limit with `sdkmetric.WithCardinalityLimit` / `View`s if needed.

## Documentation

Documentation can be found under

* [![Go Reference](https://pkg.go.dev/badge/github.com/disgoorg/oteldisgo.svg)](https://pkg.go.dev/github.com/disgoorg/oteldisgo)
* [![OpenTelemetry Documentation](https://img.shields.io/badge/OpenTelemetry%20Documentation-blue.svg)](https://opentelemetry.io/docs/languages/go/)

## Troubleshooting

For help feel free to open an issue or reach out on [Discord](https://discord.gg/TewhTfDpvW)

## Contributing

Contributions are welcomed but for bigger changes we recommend first reaching out via [Discord](https://discord.gg/TewhTfDpvW) or create an issue to discuss your problems, intentions and ideas.

## License

Distributed under the [![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE). See LICENSE for more information.

## Supported by Jetbrains

<a href="https://www.jetbrains.com/community/opensource" target="_blank" title="Jetbrain Open Source Community Support"><img src="https://resources.jetbrains.com/storage/products/company/brand/logos/jb_beam.png" alt="Jetbrain Open Source Community Support" width="400px">
