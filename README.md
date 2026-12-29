# go-meshtastic-agent (Under development...)

<p align="center">
  <img alt="Go" src="https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white">
  <img alt="Meshtastic" src="https://img.shields.io/badge/Meshtastic-67EA94">
  <img alt="Discord" src="https://img.shields.io/badge/Discord-5865F2?logo=discord&logoColor=white">
  <img alt="Linux" src="https://img.shields.io/badge/Linux-FCC624?logo=linux&logoColor=black">
  <img alt="macOS" src="https://img.shields.io/badge/macOS-000000?logo=apple&logoColor=white">
</p>

A long-running agent written in Go that connects to a [Meshtastic](https://meshtastic.org) radio. It:

- listens to the mesh network and forwards received text messages to a Discord channel through a webhook;
- sends messages over the mesh with the `send` subcommand.

## Requirements

- Go 1.27+
- A Meshtastic radio connected over USB (serial port) or reachable over TCP (IP address, port 4403)
- Optional: a Discord webhook URL

## Installation

```sh
git clone git@github.com:MozartHella/go-meshtastic-agent.git
cd go-meshtastic-agent
go build -o meshtastic_agent .
```

## Configuration

The Discord webhook is read from the `DISCORD_WEBHOOK_URL` environment variable. If it is not set, the Discord relay is disabled and messages are only logged.

```sh
cp .env.exemple .env      # then fill in DISCORD_WEBHOOK_URL
set -a; source .env; set +a
```

> [!WARNING]
> The webhook URL is a secret: anyone who has it can post in your channel. Never commit it.

Flags can also be loaded from a YAML file with `--config`.

## Usage

### Run the agent

```sh
./meshtastic_agent --radiodevpath /dev/cu.usbserial-0001 --debug
```

The agent runs until `Ctrl+C` (or `SIGTERM`), or until the radio connection is lost.

### Send a message

```sh
./meshtastic_agent send --radiodevpath /dev/cu.usbserial-0001 --message "Hello mesh!"
```

> [!IMPORTANT]
> For now, stop the agent before using `send`: both open the serial port and would steal each other's data.

### Flags

| Flag | Command | Description |
|---|---|---|
| `--radiodevpath` | all | Path to the radio, e.g. `/dev/ttyUSB0`, or its IP address (**required**) |
| `--debug` | all | Enable debug logs |
| `--jsonLog` | all | Output logs in JSON format |
| `--config` | all | Optional YAML configuration file |
| `--message` | `send` | Message to send, up to 240 bytes (**required**) |
| `--channel` | `send` | Channel index on the local radio (default `0`, the primary channel) |
| `--receiver` | `send` | Node number of the recipient (default `0`, everyone) |

## How it works

```mermaid
flowchart LR
    Mesh((Mesh network)) --> Radio[Meshtastic radio]
    Radio -- serial / TCP --> Listener[Radio listener]
    Listener -- queue of 50 messages --> Worker[Discord worker]
    Worker -- HTTPS --> Discord[(Discord webhook)]
```

- A single goroutine reads the radio. At startup it loads the node table, so messages show the sender's name (`Long name (SHORT)`) instead of a node number.
- Received text messages are pushed into a queue that a separate Discord worker drains, so a Discord outage never blocks the radio. If the queue is full, the message is dropped with a warning.
- A failed Discord post is retried up to 5 times. Mentions such as `@everyone` coming from the mesh are disabled.
- The agent's goroutines run in an `errgroup`: a fatal error (radio lost) or a signal stops everything cleanly.

## Project layout

| Package | Role |
|---|---|
| `cmd/` | CLI (Cobra + Viper): the root command runs the agent, `send` sends a message |
| `radioconn/` | Radio connection, listening loop and node table (uses [gomesh](https://github.com/lmatte7/gomesh)) |
| `discord/` | Webhook client and the worker that drains the message queue |
| `docs/` | Design notes (in French) |

## Roadmap

- [ ] Unix socket so that `send` works while the agent is running ([design notes](docs/socket-send.md))
- [ ] Filter which channels and direct messages are relayed to Discord
- [ ] Show the channel name instead of its index
- [ ] Deployment on a Raspberry Pi (arm64 build, systemd service)

🦆