#include "companion.h"
#include "esp_log.h"
void app_main(void) {
  presence_t pip = {0};
  interact(&pip, PET, 0);
  ESP_LOGI("Pip", "Core ready. Pet frame %u. Panel and radio disabled.",
           (unsigned)tick(&pip, 260));
}
