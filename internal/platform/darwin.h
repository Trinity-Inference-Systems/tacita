// macOS desktop integration for tacita (implemented in darwin.m).
#ifndef TACITA_PLATFORM_DARWIN_H
#define TACITA_PLATFORM_DARWIN_H

#include <stdint.h>

// Focus identity "bundle|pid|element-hash", malloc'd; NULL when unknown.
// *reason: 0 ok, 1 not trusted for Accessibility, 2 no focused app/window.
char *tacita_focus_identity(int *reason);

// Clipboard snapshot for tacita_restore, kept in one slot that the next
// tacita_save replaces. Returns 0 ok, 4 cannot snapshot clipboard.
int tacita_save(void);
// Clipboard paste with focus re-verification. expected may be NULL. On 0
// and 1, *mark is the pasteboard change count of the write. Returns 0 ok,
// 1 focus changed (text left on clipboard), 2 clipboard rejected, 3 not
// trusted.
int tacita_paste(const char *text, const char *expected, long *mark);
// Puts the saved snapshot back unless the pasteboard changed since mark.
void tacita_restore(long mark);
int tacita_copy(const char *text);
// chord: 0 enter, 1 ctrl+enter, 2 cmd+v. Returns 0 ok, 3 not trusted.
int tacita_key(int chord);

// Carbon global hotkeys; events arrive in tacitaHotkeyEvent(id, pressed).
// key is a portable key name ("space", "t", "f5"); mods use bit 1 ctrl,
// 2 alt, 4 shift, 8 cmd. Returns 0 ok, -1 unknown key, else OSStatus.
int tacita_hotkey_register(int id, const char *key, int mods);
void tacita_hotkeys_clear(void);
// Grabs (on 1) or releases (on 0) bare Escape as hotkey id; a no-op when
// already in that state. tacita_hotkeys_clear releases it too. Returns 0
// ok, else OSStatus.
int tacita_hotkey_escape(int id, int on);

// Fn (🌐) key monitor; events arrive in tacitaFnEvent(kind): 1 pressed alone,
// 0 released, 2 another key pressed while held. Needs Accessibility.
void tacita_fn_monitor_start(void);
void tacita_fn_monitor_stop(void);
// System "Press 🌐 key to" setting: 0 do nothing, 1 input source, 2 emoji,
// 3 dictation, -1 unset.
int tacita_fn_usage_type(void);

// Sounds: register a WAV under name, then play it.
void tacita_sound_register(const char *name, const void *wav, int len);
void tacita_sound_play(const char *name);

// Permissions: 0 not determined, 1 restricted, 2 denied, 3 granted.
int tacita_mic_status(void);
void tacita_mic_request(void);
int tacita_ax_trusted(int prompt);
// Screen & System Audio Recording, used for a meeting's system audio.
int tacita_screen_capture_allowed(void);
void tacita_screen_capture_request(void);
void tacita_open_url(const char *url);
void tacita_reveal(const char *path);
void tacita_open_path(const char *path);

// Login item (SMAppService): -1 unsupported, 0 off, 1 on, 2 needs approval.
int tacita_login_item_status(void);
// Returns NULL on success, else a malloc'd message.
char *tacita_login_item_set(int enabled);

// Main-loop flag: when set, AppKit work hops to the main queue.
void tacita_set_main_loop_running(int running);

#endif
