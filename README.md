# yandex-station-tamagotchi

`yandex-station-tamagotchi` is a Go daemon for a rooted Yandex Station Max (`YNDX-00052`, Android 9 ARM64). It shows an animated Tamagotchi pet on the front 25x16 grayscale LED matrix (`/dev/graphics/fb4`).

The binary builds with `CGO_ENABLED=0` and uses no external Go dependencies. It runs with the native Alice clock enabled and causes no clock flicker.

## Features

### Native Clock and Top LED Ring

- When the pet is hidden, the daemon does not write to `/dev/graphics/fb4` and does not trace `com.yandex.io.sdk`. The native Alice clock operates normally.
- When the pet is active, the daemon attaches a `PTRACE_SEIZE` + `PTRACE_SYSCALL` gate to the single `com.yandex.io.sdk` thread that writes to `/dev/graphics/fb4`.
- Before each `FBIOPAN_DISPLAY` call enters the kernel, the gate redirects the call to `SYS_getpid` and sets the return value to `0`. This keeps native clock frames and Alice eye frames out of the FPGA SPI queue while staying compatible with Android 9 seccomp.
- The top RGB LED ring uses separate I2C controllers (`/sys/class/leds/station2:*:ring*`). The top ring still illuminates in purple when you call Alice.

### Voice Control and Listening State

- The daemon reads `quark-native` logcat output to detect Russian voice commands. It does not log user speech.
- When a pet command matches, the daemon sends a short `KEY_VOICECOMMAND` tap to `/dev/input/event0`. This cancels the Alice dialog in approximately 50 ms before Alice speaks or starts music.
- When Alice enters the `LISTENING` state while the pet is active, the pet raises its ears and shows a `?` symbol on the LED matrix.

### Music Dancing

- The daemon detects native Yandex Music playback from `quark-native` GStreamer `[audio ...]` state changes.
- The daemon also reads `/data/local/tmp/ya-airplay/run/airplay.log` to detect audible AirPlay 2 playback from [yandex-station-airplay](https://github.com/vasyza/yandex-station-airplay).
- While music plays, the pet wears headphones, moves to the beat, shows musical notes, and displays a pulsing equalizer line.

### Live Weather and Seasonal Mode

- Every 30 minutes, the daemon reads rounded coordinates (`0.1` degree) from `geosync.state` and queries Open-Meteo over HTTPS. It uses Android `net.dns1` for DNS and `/system/etc/security/cacerts` for TLS validation.
- The background changes with local weather:
  - Rain: falling drops and an umbrella over the pet.
  - Storm: rain, lightning flashes, and a startled reaction.
  - Sun (daytime): corner sun and sunglasses on the pet.
  - Clear night: crescent moon and twinkling stars.
  - Cloudy or snow: drifting cloud or falling snow.
- From December 20 to January 15, the pet wears a winter hat and shows snow. At `00:00` on January 1, the pet starts a fireworks animation automatically.

### Pet Actions, Evolution, and Persistence

- Food: apple, fish, cupcake with flickering candle, and wrapped candy.
- Care and tricks: shower bath with bubbles, ball juggling, coffee turbo-run, 360-degree flip, scare jump, belly tickle, gift box, fireworks, visiting friend, and full-screen glass knock.
- Idle scenes: butterfly chase, yawn, sneeze, soap bubbles, and close-up glass knock.
- Persistence: the daemon saves XP, hunger, cleanliness, mood, and seasonal preference to `pet_state.json`.
- Evolution: the pet grows through four stages as care XP increases (`baby` -> `child` -> `adult` -> `royal` with a crown).

## Voice Commands

Say `"Алиса"` followed by a Russian command phrase:

| Action | Russian Command Phrases |
| --- | --- |
| Show or wake pet | `покажи тамагочи`, `включи тамагочи`, `разбуди тамагочи` |
| Hide pet and show native clock | `убери тамагочи`, `выключи тамагочи`, `покажи часы` |
| Feed (random or specific food) | `покорми тамагочи`, `дай рыбку / тортик / конфетку / яблоко тамагочи` |
| Bath | `искупай тамагочи`, `помой тамагочи`, `искупай его` |
| Play with ball | `поиграй с тамагочи`, `кинь мячик тамагочи`, `поиграй с ним` |
| Pet | `погладь тамагочи`, `погладь его` |
| Dance | `потанцуй тамагочи` |
| Coffee turbo-run | `дай кофе тамагочи`, `дай ему кофе` |
| Flip trick | `сделай сальто тамагочи`, `сделай сальто` |
| Tickle | `пощекочи тамагочи`, `пощекочи его` |
| Scare | `напугай тамагочи`, `напугай его` |
| Gift box | `подари подарок тамагочи`, `дай ему подарок` |
| Fireworks | `салют тамагочи`, `запусти салют` |
| Call friend | `позови друга тамагочи`, `позови друга` |
| Knock on glass | `постучи тамагочи` |
| Show status bars | `как дела у тамагочи`, `статус тамагочи` |
| Sleep | `уложи тамагочи спать`, `пусть поспит` |
| Toggle winter snow and hat | `включи / выключи снег тамагочи`, `надень / сними шапку тамагочи` |

## Requirements

- Rooted Yandex Station Max (`YNDX-00052`, Android 9, Linux `arm64`).
- Root SSH or ADB access.
- Kernel `ftrace` at `/sys/kernel/debug/tracing` and `ptrace` permissions.
- Go 1.24 or newer on the build machine.

## Project Layout

```text
cmd/station-tamagotchi/   CLI entry point, flag parsing, and lifecycle wiring
internal/app/             Main controller and localhost HTTP control handler
internal/display/         25x16 Frame renderer and Linux fbdev (/dev/graphics/fb4) driver
internal/fbgate/          ARM64 PTRACE_SEIZE + PTRACE_SYSCALL pre-syscall fb4 gate
internal/input/           Linux evdev KEY_VOICECOMMAND dialog cancel helper
internal/music/           Music state tracker and station-airplay log watcher
internal/pet/             Pet simulation engine, sprites, evolution, and JSON persistence
internal/voice/           Russian command parser and quark-native logcat watcher
internal/weather/         geosync.state coordinate parser and Open-Meteo HTTPS client
scripts/                  Supervisor and boot launcher scripts for the speaker
```

## Build and Install

1. Run the unit tests with the race detector:

```bash
go test -race ./...
```

2. Cross-compile the static ARM64 binary:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o station-tamagotchi ./cmd/station-tamagotchi
```

Or use `make build-arm64`.

3. Copy `station-tamagotchi`, `scripts/start.sh`, and `scripts/supervisor.sh` to `/data/local/tmp/ya-tamagotchi/` on the speaker.

4. Set executable permissions on the speaker:

```bash
chmod 755 /data/local/tmp/ya-tamagotchi/station-tamagotchi \
          /data/local/tmp/ya-tamagotchi/start.sh \
          /data/local/tmp/ya-tamagotchi/supervisor.sh
```

5. Optional: run the `ptrace` self-test on a child process before you start the daemon:

```bash
/data/local/tmp/ya-tamagotchi/station-tamagotchi -test-ptrace
```

6. Start the supervisor:

```bash
/data/local/tmp/ya-tamagotchi/start.sh
```

## Local HTTP Control

The daemon listens on `127.0.0.1:7055` by default.

- `GET /status` returns the active state, mode, stage, XP, stats, listening flag, music flag, weather, festive flag, and `fb4` gate counters.
- `GET /cmd?a=<action>` runs an action immediately. Supported actions: `show`, `hide`, `feed`, `feed_apple`, `feed_fish`, `feed_cake`, `feed_candy`, `pet`, `play`, `bath`, `dance`, `coffee`, `flip`, `scare`, `tickle`, `gift`, `fireworks`, `friend`, `knock`, `status_view`, `sleep`, `festive_on`, `festive_off`, `festive_auto`, `weather_sun`, `weather_rain`, `weather_snow`, `weather_storm`, `weather_night`, `weather_cloudy`, `weather_auto`.

## License

This project uses the MIT License. See [LICENSE](LICENSE).
