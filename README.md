# Rex Face for TECHO5

A customizable, offline digital clock home face for TECHO5 Show devices. Default title: R E X - 5. Default palette: navy and green. Change the title and choose from four high-contrast palettes in the add-on settings.

## Features

- Live clock with the device's 12/24-hour preference and IANA time zone, including daylight-saving changes.
- English date, customizable heading, and a clean layout that avoids the Show's status pill.
- Minute-based scene updates; the regular slideshow, alarms, settings and night clock retain their normal priority.
- No external network requests, telemetry, microphone or camera access, Home Assistant credentials, root privileges or listening ports. The only connection is the TECHO5 local add-on socket. The app makes no persistent writes; TECHO5 itself stores owner settings when changed. Estimated application writes: 0 MB/day during normal use (apart from daemon-managed error logs).

## Compatibility and limitations

Designed for TECHO5 Show v1.6.72 or later (api1, screen1, face1, look1). Targeted at the 960 x 480 Echo Show 5; other Show sizes and actual hardware rendering have not yet been verified. IANA time zones work via embedded tzdata; missing or unsupported zones fall back to UTC. English date only; weather is not included in v1. No automatic firmware updates or runtime downloads.

**Not listed in the TECHO5 catalog yet.** Do not flash this package or bypass signature checks. Once accepted into the catalog, install through System > Add-ons on the device setup page, grant the listed capabilities, customize its title and palette, and select the add-on in Display > Clock style. Select Classic to return to the original face.

## Build and test

Go 1.23+; standard library only. Run `go test ./...`. The GitHub Actions workflow tests the code and cross-compiles static Linux ARMv7 and ARM64 binaries. Release assets are `rex5-face-arm`, `rex5-face-arm64`, `addon.json`, and `SHA256SUMS`. Verify with `sha256sum -c SHA256SUMS`.

The included tests cover clock conversion, palettes, scene bounds and a simulated socket session including live settings changes. This is not equivalent to testing with TECHO5's official fake daemon or hardware. For official simulator testing, see the [add-on API](https://github.com/HuskerMinion/techo5/blob/main/docs/addon-api.md#the-fake-daemon).

MIT licensed. Independent community project; not affiliated with TECHO5, Amazon or the Seattle Seahawks.
