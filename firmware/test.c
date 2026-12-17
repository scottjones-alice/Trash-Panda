#include "main/companion.h"
#include <assert.h>
#include <stdio.h>
#include <stdlib.h>
static uint16_t screen[160 * 120];
static uint8_t buf[60000];
static unsigned word(FILE *f) {
  assert(fread(buf, 1, 4, f) == 4);
  return buf[0] | buf[1] << 8 | buf[2] << 16 | (unsigned)buf[3] << 24;
}
int main(int argc, char **argv) {
  assert(argc == 2);
  presence_t p = {0};
  identity_t id = {"0123456789abcdef0123456789abcdef", "Pip", 60, 45};
  assert(adopt(&p, &id));
  id.curiosity = 101;
  assert(!adopt(&p, &id));
  interact(&p, PET, UINT32_MAX - 129);
  assert(tick(&p, 0) == 1);
  assert(tick(&p, 2500) == 0 && p.action == IDLE);
  assert(!composite((uint8_t[]){0}, 1, screen, 1));
  assert(!composite((uint8_t[]){255}, 1, screen, 1));
  assert(composite((uint8_t[]){128, 0, 3, 2}, 4, screen, 2) && screen[0] == 0 &&
         screen[1] == 515);
  FILE *f = fopen(argv[1], "rb");
  assert(f);
  assert(word(f) == 0x31415054);
  for (int i = 0; i < 225; i++) {
    unsigned n = word(f);
    assert(n < sizeof buf && fread(buf, 1, n, f) == n);
    assert(composite(buf, n, screen, 160 * 120));
  }
  assert(fgetc(f) == EOF);
  fclose(f);
  puts("Validated 225 frames and state transitions");
}
