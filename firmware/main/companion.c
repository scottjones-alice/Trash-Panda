#include "companion.h"
#include <string.h>
static const uint16_t step_ms[] = {240, 90,  320, 130, 56,  220, 180, 190,
                                   200, 160, 300, 136, 172, 140, 134};
bool adopt(presence_t *p, const identity_t *f) {
  if (!p || !f || f->curiosity > 100 || f->sleepiness > 100 || f->id[32] ||
      !f->name[0] || !memchr(f->name, 0, sizeof f->name))
    return false;
  if (strspn(f->id, "0123456789abcdef") != 32)
    return false;
  p->companion = *f;
  return true;
}
void interact(presence_t *p, action_t a, uint32_t now) {
  if ((unsigned)a >= CLIP_COUNT)
    return;
  p->action = a;
  p->start_ms = now;
}
uint8_t tick(presence_t *p, uint32_t now) {
  uint32_t step = (now - p->start_ms) / step_ms[p->action];
  if (step >= 15 && p->action != IDLE && p->action != SLEEP) {
    interact(p, IDLE, now);
    return 0;
  }
  return step % 15;
}
bool composite(const uint8_t *src, size_t bytes, uint16_t *pixels,
               size_t count) {
  if (!src || !pixels)
    return false;
  size_t i = 0, pos = 0;
  while (i < bytes) {
    unsigned tag = src[i++], run = (tag & 127) + 1;
    if (run > count - pos)
      return false;
    if (tag & 128)
      pos += run;
    else {
      if (bytes - i < run * 2)
        return false;
      while (run--) {
        pixels[pos++] = (uint16_t)(src[i] | src[i + 1] << 8);
        i += 2;
      }
    }
  }
  return pos == count;
}
