# Fire TV

Fire OS refuses adb connections that start on the TV itself (Amazon change, 2023),
so an app there cannot simply connect to 127.0.0.1:5555. Connections that arrive
over a network interface from another address are accepted.

On a Fire TV the Remote Help app therefore opens a private VPN interface that holds
only two addresses, and tvlink connects to adb from the far one. Nothing else on the
TV uses that interface, so streaming and browsing are unaffected. No phone, computer
or other device in the home is needed.

## What the customer does, once

1. If Developer options is missing: Settings > My Fire TV > About, press the
   device name 7 times.
2. Settings > My Fire TV > Developer options > ADB debugging > On.
3. Install the Remote Help app, open it and press **Start**.
4. Fire OS asks to approve a **Connection request**. No button is highlighted at
   first: press **Down**, then **Right** until **OK** lights up, then select it.
5. Share the code. The first time a helper connects, tick "Always allow" and press
   OK on the "Allow USB debugging?" popup.

Step-by-step with screenshots: [setup.md](setup.md#fire-tv).

## What the helper gets

Full adb from anywhere (installs, updates, settings, keys, typing, screenshots),
while remote help is on. **Stop** in the app ends it; ADB debugging > Off turns it
off for good.

Only one VPN can run at a time on Android. If the TV uses another VPN app, starting
remote help turns that one off.

## Running the bridge on another device

tvlink can still run on a phone or computer on the same Wi-Fi, with
`--target <tv-ip>:5555`. Then nothing is installed on the TV.

## Tested

- 2026-12-25, app on a Fire TV Stick (AFTKRT, Fire OS 8.1.8.6), helper in another
  home: linked directly in 11 s, screenshot in 1.2 s, reinstall of a 12 MB app in
  12 s, and a 4K film kept playing with the link up.
- 2026-10-18, bridge on a LAN PC, Fire TV Cube (3rd gen, AFTGAZL, Fire OS 7.7.1.7):
  linked directly in 11 s, screenshot in 0.7 s, reinstall of a 9.8 MB app in 14 s.
- 2026-12-25, app on a Fire TV Cube (3rd gen, AFTGAZL, Fire OS 7.7.1.9), helper in
  another home: linked directly in 11 s, key press in 0.5 s, screenshot in about 7 s.
  Stop and New code each cut the helper off at once.
- 2026-12-26, app on a Fire TV (AFTHA004), helper in another home: linked directly in
  6 s; keys, screenshots, reading the screen and installs all worked.
- 2026-12-26, app on a Fire TV Cube (3rd gen, AFTGAZL, Fire OS 7.7.1.9), same home:
  volume, typing, install and uninstall took about 1 s each; Stop cut the helper off.
- `tvctl ui` cannot read a screen that never stops moving (a page with animated ads);
  use `tvctl screenshot` and `tvctl tap` there.
- Not yet tested: the app itself on Fire OS 6 or older.
