# Hardware decision • first physical trial

**Buy one Waveshare ESP32-S3-Touch-LCD-4.3, SKU 25948, With Touch Function.** Confirm the label, revision, 16 MB flash, 8 MB PSRAM and 800 × 480 RGB LCD with capacitive touch. SKU 30493 omits touch. Avoid substituting the 4.3B, a different resolution or a similarly named carrier. Add a USB-C data cable and a regulated 5 V USB supply rated for at least 1 A. Start on USB power. A battery and SD card are unnecessary for this trial.

This is the first candidate for support. The shipped firmware project targets a generic DevKitC, configured for 8 MB flash. **Do not flash that configuration onto this panel board.** Hardware support requires a board adapter, a matching partition table and the physical checks below. The ESP32 archive includes source and a pack, deliberately omitting a flashable binary.

## Evidence

- [Waveshare product selector](https://www.waveshare.com/esp32-s3-touch-lcd-4.3.htm) maps 25948 to the touch option and specifies 240 MHz dual-core S3, memory and five-point touch.
- [Waveshare board wiki](https://www.waveshare.com/wiki/ESP32-S3-Touch-LCD-4.3) lists the 5 V supply, RGB pins, GT911 touch controller, CH422G expander and board-specific reset, backlight and SD signals. Its FAQ names ST7701. Follow the schematic and sample for the exact revision. In the [vendor demo archive](https://files.waveshare.com/wiki/ESP32-S3-Touch-LCD-4.3/ESP32-S3-Touch-LCD-4.3-Demo.zip), ESP-IDF/08_lvgl_Porting/main/waveshare_rgb_lcd_port.c configures RGB timing, bounce buffers, CH422G and GT911. No vendor source is bundled.
- Waveshare reports 26 fps average in its single-core LVGL benchmark with ESP-IDF 5.3 and 41 Hz interface refresh at 21 MHz pixel clock. This includes special tuning, including experimental 120 MHz memory settings. Use vendor defaults for bring-up. Do not infer an application benchmark from that result.
- [Espressif RGB LCD documentation](https://docs.espressif.com/projects/esp-idf/en/stable/esp32s3/api-reference/peripherals/lcd/rgb_lcd.html) explains PSRAM contention between CPU and EDMA, flash activity, bounce buffers and shifted output when DMA starves. Check the matching IDF version for available options.

## Calculated limits

| RGB565 | Waveshare RGB | Earlier SPI option |
|---|---:|---:|
| Display | 800 × 480 | 320 × 240 |
| One framebuffer | 768,000 B | 153,600 B |
| Two buffers | 1,536,000 B | 307,200 B |
| Full-frame writes at 15 fps | 11.52 MB/s | 2.304 MB/s |
| Full-frame writes at 30 fps | 23.04 MB/s | 4.608 MB/s |
| 160 × 120 character width | 20% | 50% |

The RGB panel has five times as many pixels. At 41 Hz the **continuous** active scanout alone reads about 31.49 MB/s before rendering, arbitration or other activity. Updating only the character reduces drawing work but scanout continues. A hypothetical 40 MHz single-data-line SPI panel with its own display RAM tops out at 5 MB/s before overhead. Partial updates help SPI substantially. Full 30 fps SPI redraws leave very little margin.

Measured file sizes from this revision, independent of device speed, are 2,444,162 bytes for 225 frames, 11,862 bytes for the largest packet and 175,353 bytes for the largest packed clip. Stream from flash with one clip in PSRAM. Two panel buffers plus a 38,400-byte source canvas, 153,600-byte 2× output scratch and that clip total 1,903,353 bytes, about 23% of 8 MiB. Additional memory is needed for the system, stacks, wireless and allocation overhead. Two optional ten-line RGB bounce buffers would require another 32,000 bytes of DMA-capable internal memory. Measure largest free blocks as well as totals.

**Playback assessment:** plausible for 15–18 distinct active poses/s at 320 × 240 over a static scene, subject to testing. The current 160 × 120 pack retains every other frame. Run uses 56 ms per pose, walk 90 ms and sleep 320 ms. Preserve these durations even when the panel refreshes faster. Updating a 320 × 240 region at 18 Hz writes 2.76 MB/s before background restoration and double-buffer maintenance. Avoid copying the full panel each tick. Retain a background, invalidate both old and new bounds, keep both buffers coherent and swap at VSYNC. Test bounce buffers if needed. A scaled 160 px asset loses fur detail. Evaluate true 320 px clips after measuring flash space, with a new format or SD storage if needed. A naïve fourfold pack would approach 9.8 MB.

Choose the smaller 320 × 240 SPI alternative if minimising bus complexity, price or enclosure size matters most. For a desk companion, the larger panel leaves space for touch controls and a habitat. Its memory capacity is sufficient on paper. Continuous RGB bandwidth under load is the deciding risk.

## Board acceptance order

1. Photograph labels privately, save the factory image using vendor instructions, record revision and run the matching vendor RGB and touch demo. Confirm actual memory sizes, RGB colour bars, orientation, backlight, all corner coordinates and centre. Repeat ten cold boots.
2. Create an isolated board configuration using the confirmed schematic, flash settings, PSRAM mode, GT911 and CH422G reset sequence. Reserve at least 4 MiB read-only asset space. Rebuild and review the partition map before any write. Keep the generic serial project as a separate smoke target.
3. Add the board adapter around companion.h and the validated packet decoder. Measure an hour of loops alternating idle and run, then repeat with touch and Wi-Fi load. Log frame submission time, missed deadlines, heap minima and largest free blocks. Aim for 95th percentile decode plus draw under 45 ms for run, touch response under 150 ms, fewer than 1% missed animation deadlines, zero visible shifts, tearing, crashes, watchdog resets or sustained memory loss. Check full-frame corruption during flash activity.
4. Record results against the actual board revision. Defer official support until this passes. Pairing is a separate future port. Do not enable network services on the older generic smoke build.
