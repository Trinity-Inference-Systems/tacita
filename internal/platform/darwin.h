// macOS desktop integration for dictatr (implemented in darwin.m).
#ifndef DICTATR_PLATFORM_DARWIN_H
#define DICTATR_PLATFORM_DARWIN_H

#include <stdint.h>

// Focus identity "bundle|pid|element-hash", malloc'd; NULL when unknown.
// *reason: 0 ok, 1 not trusted for Accessibility, 2 no focused app/window.
char *dictatr_focus_identity(int *reason);

// Clipboard paste with focus re-verification. expected may be NULL.
// Returns 0 ok, 1 focus changed (text left on clipboard), 2 clipboard
// rejected, 3 not trusted, 4 cannot snapshot clipboard.
int dictatr_paste(const char *text, const char *expected);
int dictatr_copy(const char *text);
// chord: 0 enter, 1 ctrl+enter, 2 cmd+v. Returns 0 ok, 3 not trusted.
int dictatr_key(int chord);

// Carbon global hotkeys; events arrive in dictatrHotkeyEvent(id, pressed).
// key is a portable key name ("space", "t", "f5"); mods use bit 1 ctrl,
// 2 alt, 4 shift, 8 cmd. Returns 0 ok, -1 unknown key, else OSStatus.
int dictatr_hotkey_register(int id, const char *key, int mods);
void dictatr_hotkeys_clear(void);
// Grabs (on 1) or releases (on 0) bare Escape as hotkey id; a no-op when
// already in that state. dictatr_hotkeys_clear releases it too. Returns 0
// ok, else OSStatus.
int dictatr_hotkey_escape(int id, int on);

// Fn (🌐) key monitor; events arrive in dictatrFnEvent(kind): 1 pressed alone,
// 0 released, 2 another key pressed while held. Needs Accessibility.
void dictatr_fn_monitor_start(void);
void dictatr_fn_monitor_stop(void);
// System "Press 🌐 key to" setting: 0 do nothing, 1 input source, 2 emoji,
// 3 dictation, -1 unset.
int dictatr_fn_usage_type(void);

// Sounds: register a WAV under name, then play it.
void dictatr_sound_register(const char *name, const void *wav, int len);
void dictatr_sound_play(const char *name);

// Permissions: 0 not determined, 1 restricted, 2 denied, 3 granted.
int dictatr_mic_status(void);
void dictatr_mic_request(void);
int dictatr_ax_trusted(int prompt);
// Screen & System Audio Recording, used for a meeting's system audio.
int dictatr_screen_capture_allowed(void);
void dictatr_screen_capture_request(void);
void dictatr_open_url(const char *url);
void dictatr_reveal(const char *path);
void dictatr_open_path(const char *path);

// Login item (SMAppService): -1 unsupported, 0 off, 1 on, 2 needs approval.
int dictatr_login_item_status(void);
// Returns NULL on success, else a malloc'd message.
char *dictatr_login_item_set(int enabled);

// Main-loop flag: when set, AppKit work hops to the main queue.
void dictatr_set_main_loop_running(int running);

#endif
