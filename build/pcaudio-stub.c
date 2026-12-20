/* Speech-Enabled Boot: sustituto mínimo de libpcaudio.so.0 (GPLv3).
 *
 * espeak-ng depende de libpcaudio, que a su vez arrastra PulseAudio, X11,
 * systemd, etc. Speech-Enabled Boot solo usa "espeak-ng --stdout" (el audio sale por
 * aplay), así que estas funciones nunca reproducen nada: devuelven error.
 */
#include <stddef.h>
#include <stdint.h>

struct audio_object;

struct audio_object *create_audio_device_object(const char *d, const char *a, const char *desc)
{ (void)d; (void)a; (void)desc; return NULL; }
int audio_object_open(struct audio_object *o, int fmt, uint32_t rate, uint8_t ch)
{ (void)o; (void)fmt; (void)rate; (void)ch; return -1; }
void audio_object_close(struct audio_object *o) { (void)o; }
void audio_object_destroy(struct audio_object *o) { (void)o; }
int audio_object_write(struct audio_object *o, const void *d, size_t n)
{ (void)o; (void)d; (void)n; return -1; }
int audio_object_drain(struct audio_object *o) { (void)o; return 0; }
int audio_object_flush(struct audio_object *o) { (void)o; return 0; }
const char *audio_object_strerror(struct audio_object *o, int e)
{ (void)o; (void)e; return "sin audio (stub de Speech-Enabled Boot)"; }
