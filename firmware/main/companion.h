#pragma once
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
typedef enum {
  IDLE,
  WALK,
  SLEEP,
  PET,
  RUN,
  SIT,
  WAKE,
  STRETCH,
  LOOK,
  SNIFF,
  BREATHE,
  SCRATCH,
  EAT,
  RUMMAGE,
  PLAY,
  CLIP_COUNT
} action_t;
typedef struct {
  char id[33];
  char name[321];
  uint8_t curiosity, sleepiness;
} identity_t;
typedef struct {
  identity_t companion;
  action_t action;
  uint32_t start_ms;
} presence_t;
bool adopt(presence_t *p, const identity_t *profile);
void interact(presence_t *p, action_t action, uint32_t now);
uint8_t tick(presence_t *p, uint32_t now);
// Decode one packet of transparent/literal runs over an existing RGB565 buffer.
bool composite(const uint8_t *src, size_t bytes, uint16_t *pixels,
               size_t count);
