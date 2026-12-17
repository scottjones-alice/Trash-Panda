# ESP32-S3 bench guide

## First hardware trial

Choose **Waveshare ESP32-S3-Touch-LCD-4.3, SKU 25948** for the initial RGB bench trial. See [the sizing and support decision](../docs/hardware.md). Do not use the generic DevKitC image on that board. The packaged pip.tpa is at the archive root. Use the full source archive to regenerate it.

## Smaller SPI alternative

Prefer an integrated ESP32-S3 touchscreen development board with **16 MB flash and 8 MB PSRAM** (often N16R8), 2.4 GHz Wi-Fi, a 320×240 or 240×320 colour panel and capacitive touch. A 2.8–3.5 inch panel is a good first target. An SPI ILI9341 or ST7789 with a documented I²C FT6x36 or GT911 touch controller is a reasonable candidate. Confirm exact chip suffix, resolution, panel orientation, colour order, bus width, backlight polarity and touch IC with the seller.

Require a public schematic, pin map and working ESP-IDF LCD and touch samples for that exact revision. Check the PSRAM type and size separately from flash. Prefer USB-C data, serial monitor, boot and reset access. Buy a data cable and use a regulated USB supply meeting the manufacturer's rating. No battery needed. Avoid buying on screen diagonal or board name alone. This is a purchasing target. No specific board has passed testing.

A 160×120 RGB565 canvas needs 38,400 bytes. Two 320×240 RGB565 buffers take 307,200 bytes. The current animation pack uses 2,444,162 bytes. Reserve about 4 MiB in flash for assets plus app, settings and future updates. No partition table for assets is installed yet.

## What runs today

This is an ESP-IDF serial smoke project. app_main exercises the state API and logs a frame number. No screen, radio, touch, PSRAM or persistent storage is initialised. Leave Wi-Fi off until the authenticated protocol in [../docs/protocol.md](../docs/protocol.md) has a reviewed ESP implementation. The generic S3 build target checks compilation only. Update the build target, flash mode, partition map and PSRAM mode for the actual board before flashing.

## Build and flash

From this directory, install [Espressif's ESP-IDF tools](https://docs.espressif.com/projects/esp-idf/en/stable/esp32s3/get-started/index.html) and open an activated IDF shell. A reproducible alternative for the bench build is PlatformIO Core with the pinned platform in platformio.ini. Use one workflow per clean checkout.

```sh
idf.py set-target esp32s3
idf.py menuconfig
idf.py build
idf.py -p COM5 flash monitor
```

Replace COM5 with the board port. In PlatformIO use `pio run -e s3`, then `pio run -e s3 -t upload --upload-port COM5` and `pio device monitor -p COM5 -b 115200`. Confirm the board settings match first. Flashing writes over existing firmware. Preserve the vendor image and run its panel and touch sample first. Expect a single “Core ready. Pet frame 2” log, without display output.

## Build assets and run the host test

With Python 3, Pillow and a C11 compiler in the full source tree run

```sh
python3 pack.py pip.tpa
cc -std=c11 -Wall -Werror test.c main/companion.c -o check
./check pip.tpa
```

TPA1 begins with ASCII TPA1 and contains 15 actions in mobile/poses/clips.json order. Every second pose is retained, yielding 15 frames per action. Each frame is prefixed with a little-endian uint32 packet length. Runs use one byte. Bit 7 skips background pixels, bits 0–6 encode length minus one. Literal runs contain little-endian RGB565. Alpha below 128 is transparent. Read sequentially or index the length prefixes once at boot. Decode onto a fresh background buffer, discard malformed frames and only then blit. Keep the bus-specific byte swap in the panel driver.

## Hardware acceptance after purchase

1. Identify board revision and verify flash and PSRAM sizes using the vendor sample. Check boot stability for ten resets.
2. Test red, green, blue and orientation corners. Verify touch coordinates at corners and centre. Confirm the display and touch buses coexist.
3. Implement a board adapter around main/companion.h. Zero-initialise presence_t, validate the identity before adopt, map taps to interact and call tick with a monotonic millisecond clock. No panel types enter this interface.
4. Stream the pack from a read-only partition. Measure frame times, free heap and transfer failures for 30 minutes. Target 15 fps for active clips and under 150 ms tap response. Reject any watchdog resets or visible tearing.
5. Add authenticated import only after display and power acceptance. Confirm no secrets appear in serial logs.

### Verified build environment

PlatformIO Core 6.2.0, platform espressif32 6.4.0, ESP-IDF 5.1.1, Python 3.12 and setuptools below 81 for pkg_resources. Run `python -m pip install platformio==6.2.0 "setuptools<81"` inside a virtual environment. Then run `pio run -e s3 -j 2`. The generic DevKitC target generated an 8 MB flash configuration. Reconfigure for the real board. This older pinned IDF is for a non-networked bench exercise. Reassess a supported, patched toolchain before enabling radio features.
