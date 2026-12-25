# tvctl

Set up and control Android TV, Google TV and Fire TV devices from anywhere, from
the command line. Built so a person or an AI agent can say "install Stremio on
these 20 TVs" and have it done in parallel.

- **One small Go binary.** Wraps adb: keys, typing, installs, settings,
  screenshots, an on-screen element list for agents, and YAML setup scripts that
  run on many TVs at once.
- **Works from any network, with no server to run or pay for.** The two ends find
  each other through public Nostr relays (two sealed notes) and free public STUN,
  then connect directly with WebRTC. See [docs/architecture.md](docs/architecture.md).
- **Consent first.** The TV owner turns on ADB, approves the helper once, and can
  stop it at any time.

> Status: early. The CLI works against TVs on the same network, and the direct
> link has been tested between two homes with the Remote Help app on a Fire TV
> Stick and a Fire TV Cube, and with an NVIDIA Shield. The full consent screens
> are next.

## Quick start (same network)

```sh
go build -o tvctl ./cmd/tvctl
./tvctl add living-room 192.168.1.50      # turn on ADB debugging on the TV first
./tvctl info -t living-room
./tvctl install stremio.apk -t living-room
./tvctl ui -t living-room                 # what is on screen, for agents
./tvctl run stremio.yaml -g customers     # see docs/scripts.md
```

Add `--json` to any command for machine-readable output.

## From anywhere

On Android TV, Google TV, Fire TV and the NVIDIA Shield, the TV owner installs the
**Remote Help** app (`android/`, an early test build) and presses **Start**. It
runs tvlink on the TV and shows the pairing code. On the helper's machine, pair
once, then connect by name whenever remote help is on:

```sh
tvctl pair den                            # type the code from the TV
tvctl link den                            # keeps running; use a second terminal
tvctl screenshot -t den -o shot.png
```

Build it with Go, the Android SDK and NDK:

```sh
ANDROID_NDK_HOME=/path/to/ndk android/build-tvlink.sh
cd android && ./gradlew assembleRelease
```

To run the bridge by hand instead, on any device that reaches the TV, run tvlink.
It creates a pairing code file and waits:

```sh
tvlink --code-file tvlink.code --target <tv-ip>:5555
```

Then pair with `tvctl pair <name> --code-file tvlink.code`.

The TV owner first turns on ADB once; see [docs/setup.md](docs/setup.md).

## Docs

- [Customer setup, per device, with screenshots](docs/setup.md)
- [Architecture and connection modes](docs/architecture.md)
- [How it works on Fire TV](docs/fire-tv.md)
- [Setup scripts](docs/scripts.md)

![TV app screens (design sample)](docs/screenshots/tv-onboarding.png)

## Use it responsibly

This gives full control of a TV. Only connect to devices whose owner has agreed,
and never share a pairing code you were given.

## License

MIT
