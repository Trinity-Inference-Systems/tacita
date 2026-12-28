# Tacita

**Talk instead of typing, on your own computer.** Tacita is a free, open-source dictation app for macOS, Windows and Linux (Wayland). Hold a key, speak, let go: the text appears wherever your cursor is. It can also take meeting notes with the speakers labelled.

Speech recognition runs on your machine with [transcribe.cpp](https://github.com/handy-computer/transcribe.cpp) across three offline speech models (NVIDIA's [Parakeet Unified English](https://huggingface.co/nvidia/parakeet-unified-en-0.6b) 0.6B, Parakeet European across 24 European languages, and Cohere Transcribe 2.0 Nano across Arabic, Chinese, Greek, Japanese, Korean, Vietnamese, and 8 European languages) and [sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx) (live preview, voice activity, wake words and meeting speakers). Your voice never leaves the computer. There is no account, subscription or usage limit. If you like the hold-a-key-and-talk workflow of apps such as [Wispr Flow](https://wisprflow.ai) but want it free, open source and self-hosted, this is that.

![The Tacita pill: resting, hovered, dictating, recording a meeting, and after pasting](docs/images/overlay.png)

## Features

- **Dictate into any app.** On a Mac, hold **fn**, speak and release. On every platform you can also use a shortcut. The text is pasted at the cursor and your clipboard is put back afterwards.
- **Fast, accurate transcripts.** Tacita transcribes while you talk, a sentence at a time with the sentences before it as context, so long dictations and pauses mid-thought come out as one coherent text and little is left to do when you stop.
- **Live preview.** A small pill on the edge of the screen shows a waveform of your voice and your last few words as you speak.
- **Hands-free.** Say "hey voice", dictate, then say "voice send". Tacita pastes the text and presses Return, which is handy for chat and AI prompts.
- **Meeting notes.** Record a conversation and get a Markdown transcript with timestamps and labelled speakers. A language model of your choice can add a summary. Optionally the other side of a call is transcribed from the computer's own audio.
- **Your voice only.** With your voice set up, words other people nearby say while you dictate are left out.
- **Collaborative drafts.** Several people can talk around one microphone. Tacita pastes an editable draft labelled by speaker.
- **Cleanup.**
  - Your own vocabulary, plus a list of names and terms that Tacita biases during decoding and matches by sound afterwards, so a word it mishears still comes out spelled your way. Words on Screen also picks up technical terms and names from the focused window title.
  - Removal of filler words.
  - Spoken emoji, for example "thumbs up emoji".
  - Numbers in digits: "twenty five" becomes 25.
  - Optional spoken punctuation and layout: "comma", "question mark", "new line", "new paragraph".
  - Snippets that turn a keyword into fixed text, plus spoken clipboard splice: say "my clipboard" inside a dictation to drop your clipboard text in verbatim.
  - Optional Flow mode (Settings › Dictation, `schizo_post` under `[polish]`): everything lowercase with no punctuation or formatting. Custom words and filler removal still apply; numbers, emoji, spoken commands, snippets and AI polish are skipped. It applies to raw dictations too.
- **Optional AI polish.** Point Tacita at [Ollama](https://ollama.com) or any OpenAI-compatible server to fix grammar and contextual recognition errors. It compares the final transcript with the live recognizer's independent hypothesis and your preferred vocabulary. It is off until you set an endpoint.
- **Optional per-app auto-send.** Allowlist apps under `exec.yolo_apps` in `config.toml` if you want Tacita to wait briefly (cancel with Esc) and press Return after pasting.
- **Nothing is lost.** If text can't be pasted, Tacita copies it and keeps it for 24 hours. Press **⌃⌥V** (Ctrl+Alt+V) to paste your last dictation again.
- **Scriptable & local MCP.** `tacita ctl stop --print` hands the finished text to a script instead of pasting it, so window managers, launchers and desktop setups such as Omarchy can drive Tacita. `tacita mcp` starts a read-only local MCP server over stdio for searching and reading your dictation history and meeting notes.
- **Private.** Audio and transcripts stay on your computer. Models are downloaded once from their publishers and checked against pinned SHA-256 hashes.

Tacita supports 30 languages across three offline speech models: **Parakeet English** (default), **Parakeet European** (24 European languages with automatic language detection), and **Cohere Asia & MENA** (Arabic, Chinese, Greek, Japanese, Korean, and Vietnamese, plus 8 European languages). Set `language` under `[asr]` in `config.toml` and Tacita routes to the matching model automatically.

## Requirements

| | macOS | Windows | Linux |
| --- | --- | --- | --- |
| System | macOS 13 Ventura or later. Built and used on Apple silicon; Intel Macs should work but are untested. | Windows 10 or 11, x64. Tested on Windows Server 2022. | Wayland with GNOME 45 or later, KDE Plasma, Hyprland, Sway or niri. X11 sessions are untested. |
| To build from source | Go 1.24 or later, CMake and the Xcode Command Line Tools | Go 1.24 or later, CMake, mingw-w64 (gcc, g++ and windres) and zip. On Windows, MSYS2 provides them. | Go 1.24 or later, gcc, g++, CMake, pkg-config and the GTK 3 headers (plus glslc, spirv-headers and libvulkan-dev for Vulkan) |
| To run | Nothing else | Nothing else | wl-clipboard and XWayland, plus wtype on Hyprland, Sway and niri |
| Disk | About 520 MB for English core models; optional multilingual models add 720 MB, and meeting notes add 52 MB | Same | Same |

While it runs, Tacita uses about 480 MB of idle RAM on GPU backends (around 560 MB peak, plus ~360 MB of GPU memory for the quantized weights) or around 800 MB peak on CPU-only machines, measured on Linux x86_64. The models stay loaded so dictation starts right away, and compute scratch is freed between dictations.

macOS is the main platform. Windows and Linux support is newer and has had less real-world use, so bug reports are welcome.

## Install on macOS

1. Install Tacita with Homebrew (Apple silicon):

   ```sh
   brew tap integral-inference/tap https://gitlab.com/integral-inference/homebrew-tap
   brew install --cask integral-inference/tap/tacita
   ```

   Release builds are signed ad hoc, so Gatekeeper blocks the first launch: click **Open Anyway** in System Settings › Privacy & Security, or run `xattr -dr com.apple.quarantine /Applications/Tacita.app`. After each upgrade, allow Microphone and Accessibility again.

   To build it yourself instead (this also works on Intel Macs):

   ```sh
   xcode-select --install    # Xcode Command Line Tools; skip if already installed
   brew install go cmake     # or install Go 1.24+ from https://go.dev/dl and CMake
   git clone https://gitlab.com/integral-inference/tacita.git
   cd tacita
   scripts/install           # builds ~/Applications/Tacita.app and links ~/.local/bin/tacita
   ```

   If `~/.local/bin` is not on your `PATH`, add it or run `~/.local/bin/tacita` directly.

2. Download the speech models. You only need to do this once.

   ```sh
   tacita models install                # English core models (about 520 MB)
   tacita models install --multilingual # optional European + Asia & MENA models (30 languages, 720 MB)
   tacita models install --meeting      # optional speaker and echo models for meeting notes (52 MB)
   ```

3. Start it.

   ```sh
   tacita start            # or open Tacita from Applications
   ```

A small pill appears on the right edge of the screen and an icon appears in the menu bar. Tacita has no Dock icon.

### Permissions on macOS

macOS asks for two permissions. Allow both, either when asked or in System Settings › Privacy & Security.

- **Microphone**, so that Tacita can hear you.
- **Accessibility**, so that Tacita can paste into the app you are using, press Return for the end phrase and notice the fn key. Until you allow it, Tacita copies the text instead of pasting it and shows an **Allow** button on the pill.

To dictate by holding **fn**, open System Settings › Keyboard and set **Press 🌐 key to** to **Do Nothing**. Otherwise holding fn also opens the emoji picker or switches the input source. If you let go of fn within a moment of pressing it, Tacita treats it as an accidental press and discards the recording.

`scripts/install` signs the app with your Developer ID if your keychain has one. Otherwise it signs the app ad hoc, which works fine on your own Mac. Because the app was built locally, Gatekeeper does not block it.

## Install on Windows

1. Download `tacita-2.1.1-windows-x64.zip` from the [Releases page](https://gitlab.com/integral-inference/tacita/-/releases).

   To build it yourself instead, install [Go](https://go.dev/dl) and [MSYS2](https://www.msys2.org) on Windows, then open the **MSYS2 MINGW64** shell:

   ```sh
   pacman -S --needed git zip mingw-w64-x86_64-gcc mingw-w64-x86_64-cmake
   export PATH="$PATH:/c/Program Files/Go/bin"
   git clone https://gitlab.com/integral-inference/tacita.git
   cd tacita
   CC=gcc CXX=g++ WINDRES=windres scripts/build-windows
   ```

   You can also cross-compile on a Mac (`brew install mingw-w64 cmake`) or on Linux (`sudo apt install gcc-mingw-w64-x86-64 g++-mingw-w64-x86-64 binutils-mingw-w64-x86-64 cmake zip`) by running `scripts/build-windows`. Either way, the result is `dist/tacita-<version>-windows-x64.zip`.

2. Unzip it to a folder you keep, for example `%LOCALAPPDATA%\Programs\Tacita`. The folder holds two programs:
   - **Tacita App.exe** is the app.
   - **tacita.exe** is the same program for the command line.

3. Download the speech models. Open a terminal in that folder and run:

   ```powershell
   .\tacita.exe models install                # English core models (about 520 MB)
   .\tacita.exe models install --multilingual # optional European + Asia & MENA models (30 languages)
   .\tacita.exe models install --meeting      # optional speaker models for meeting notes
   ```

4. Double-click **Tacita App.exe**. The pill appears on the right edge of the screen, and an icon appears in the notification area. Windows may first put the icon in the overflow behind **^**; you can drag it onto the taskbar.

5. Optionally, turn on Settings › System › **Open at login**. To add Tacita to the Start menu, right-click **Tacita App.exe** and choose **Pin to Start**.

Windows doesn't ask for permission. In Settings › Privacy & security › Microphone, make sure **Microphone access** and **Let desktop apps access your microphone** are both on. Windows Server turns microphone access off by default.

Windows has no fn key for apps. To dictate, press **Ctrl+Alt+Space** once to start and again to finish, or hold it and let go when you're done.

## Install on Linux

Tacita runs on Wayland desktops: GNOME 45 or later, KDE Plasma, Hyprland (including Omarchy), Sway and niri.

1. Install Tacita. Download the package for your system from the [Releases page](https://gitlab.com/integral-inference/tacita/-/releases):

   ```sh
   # Ubuntu 22.04 or later, Debian 12 or later
   sudo apt install ./tacita_2.1.1-1_amd64.deb
   # Fedora 39 or later
   sudo dnf install ./tacita-2.1.1-1.x86_64.rpm
   # Arch, from the AUR
   yay -S tacita-bin
   ```

   This installs the program in `/usr/lib/tacita`, the `tacita` command, the app launcher and icon, the GNOME focus extension and the `tacita` systemd user unit. None of it is enabled automatically.

   On other distributions, unpack `tacita-2.1.1-linux-x86_64.tar.gz` anywhere and run `tacita` from that folder, keeping the `lib` folder beside it. Its `share` folder holds the launcher, icon, systemd user unit and GNOME extension in the layout of `~/.local/share`. You need GTK 3 and wl-clipboard. Builds for 64-bit Arm are published as well but haven't been tried on Arm hardware yet.

   To build from source instead, install Go 1.24 or later (the `golang-go` package in Ubuntu 24.04 is too old; get Go from [go.dev/dl](https://go.dev/dl) or run `sudo snap install go --classic`) and the build tools, then run the installer:

   ```sh
   # Ubuntu or Debian
   sudo apt install git gcc g++ cmake pkg-config libgtk-3-dev wl-clipboard
   # Fedora
   sudo dnf install git gcc gcc-c++ cmake pkgconf-pkg-config gtk3-devel wl-clipboard
   # Arch
   sudo pacman -S git go gcc cmake pkgconf gtk3 wl-clipboard

   git clone https://gitlab.com/integral-inference/tacita.git
   cd tacita
   scripts/install --desktop
   ```

   This puts the program in `~/.local/lib/tacita`, the `tacita` command in `~/.local/bin`, and the launcher, icon, GNOME focus extension and the `tacita` and `ydotoold` systemd user units in your home folder, without enabling any of them.

2. Let Tacita press the paste shortcut. Tacita puts the text on the clipboard and then presses the paste shortcut for you. How it does that depends on your desktop:
   - **Hyprland, Sway, niri:** install `wtype`. It types through the compositor's virtual keyboard and needs no special permissions.
   - **GNOME and KDE Plasma:** after step 3, open Settings › Overview and click **Allow…** next to **Keyboard control**. Your desktop asks once (it calls this remote desktop or remote interaction; Tacita only uses the keyboard) and remembers your answer. On GNOME a sharing icon shows in the top bar for a few seconds after each paste. Tacita never asks in the middle of a paste. This needs xdg-desktop-portal 1.19 or later, which Ubuntu 25.04, Debian 13, Fedora 42 and later ship.
   - **Older desktops, or if you prefer it:** ydotool works everywhere but writes to `/dev/uinput`, which needs a udev rule and membership of the `input` group. Members of that group can read every input device, including the keyboard, so consider this before you grant it.

     ```sh
     sudo apt install ydotool          # or dnf / pacman
     sudo install -m 644 packaging/linux/99-tacita-uinput.rules /etc/udev/rules.d/   # from a source checkout
     sudo usermod -aG input "$USER"
     ```

     Restart the computer afterwards. ydotool 1.x (Fedora, Arch, Debian 13 and later) also needs its daemon: `systemctl --user enable --now ydotoold`. Ubuntu 24.04 and Debian 12 ship 0.1.x, which works without it. Only 1.x mentions `YDOTOOL_SOCKET` in `ydotool help`.

3. Download the models and start Tacita.

   ```sh
   tacita models install            # add --multilingual for 30 languages, --meeting for meeting notes
   tacita start
   ```

4. Connect the shortcuts. Settings › Shortcuts shows what applies to your desktop.
   - **GNOME 48 or later and KDE Plasma:** Tacita registers its shortcuts with the desktop the first time it starts, and the desktop asks you to confirm them. From then on the desktop owns the keys, so change them in its keyboard settings. Holding the start shortcut records until you let go.
   - **Older GNOME:** click **Apply GNOME shortcuts** in Settings › Shortcuts, or run `tacita shortcuts apply`. GNOME already uses Ctrl+Alt+T to open a terminal, which is also Tacita's default on/off shortcut; change one of them first if you use both.
   - **Hyprland:** Tacita registers its shortcuts with Hyprland's desktop portal, but Hyprland gives them keys only through your config. Add global binds to `~/.config/hypr/hyprland.conf`; Settings › Shortcuts shows them for your configured keys, ready to copy:

     ```
     bind = CTRL ALT, space, global, tacita:push
     bind = CTRL ALT, t, global, tacita:toggle
     bind = CTRL ALT, x, global, tacita:cancel
     bind = CTRL ALT, v, global, tacita:paste-last
     ```

     Hyprland passes both the press and the release of a global bind to Tacita, so holding the start shortcut records until you let go and a tap starts hands-free dictation. `tacita:raw` dictates without cleanup.
   - **Sway, niri, or Hyprland without the portal:** bind the commands yourself. For hold to talk, bind `tacita ctl ptt` to the key press and `tacita ctl ptt-stop` to its release:

     ```
     # Hyprland
     bind  = CTRL ALT, space, exec, tacita ctl ptt
     bindr = CTRL ALT, space, exec, tacita ctl ptt-stop
     # Sway
     bindsym Ctrl+Mod1+space exec tacita ctl ptt
     bindsym --release Ctrl+Mod1+space exec tacita ctl ptt-stop
     ```

     The other commands are `tacita ctl push` (start or finish), `ctl cancel`, `ctl toggle`, `ctl paste-last` and `ctl raw`; see [Command line](#command-line).

5. Let Tacita check the window before it pastes (recommended). Tacita pastes only if the window that had focus when it finished still has it, and only then lets the spoken end phrase press Return.
   - **GNOME:** run `gnome-extensions enable gnome_focus@tacita`. If GNOME has not found the extension yet, log out and back in first.
   - **Hyprland, Sway, niri:** nothing to do; Tacita asks `hyprctl`, `swaymsg` or `niri msg`.
   - **KDE Plasma** doesn't tell apps which window has focus, so Tacita pastes without checking and the end phrase doesn't press Return.

6. Start Tacita at login (optional): `systemctl --user enable tacita`, or Settings › System › Startup. The launcher and `tacita start` always go through this unit when it is installed, so only one Tacita runs, and they pass your session's display, desktop and locale settings to it. If Tacita is already running, the pill shows itself; if it runs on another display (after you log in again, say), it moves to yours. Logs are in `journalctl --user -u tacita`.

   Hyprland, Sway and niri don't share their environment with systemd. `tacita start` passes it along, and the service also finds the running Wayland display and compositor socket by itself. If your session starts `graphical-session.target` (uwsm, which Omarchy uses, or recent Hyprland), enabling the unit is enough. Otherwise start Tacita from your compositor's config:

   ```
   # Hyprland
   exec-once = dbus-update-activation-environment --systemd WAYLAND_DISPLAY XDG_CURRENT_DESKTOP HYPRLAND_INSTANCE_SIGNATURE
   exec-once = tacita start
   # Sway
   exec dbus-update-activation-environment --systemd WAYLAND_DISPLAY XDG_CURRENT_DESKTOP SWAYSOCK
   exec tacita start
   ```

Apps can't see the fn key on Linux. To dictate, press the shortcut once to start and again to finish, hold it where your desktop reports key releases (GNOME 48 or later, KDE Plasma, Hyprland global binds, or `ptt`/`ptt-stop` binds), or click the microphone on the pill.

**Final recognizer backend (`transcribe.cpp` v0.6.0).** Release builds and `scripts/install` bundle [transcribe.cpp](https://github.com/handy-computer/transcribe.cpp) v0.6.0 and install the 356 MB quantized Parakeet Unified English 0.6B model by default, with optional multilingual GGUF models for 30 languages (`Parakeet European`, 368 MB; `Cohere Asia & MENA`, 352 MB) via `tacita models install --multilingual` or Settings › Models. By default (`asr.engine = "auto"`), Tacita runs on Metal (Apple Silicon), Vulkan (Linux when a Vulkan driver is present; loaded dynamically so systems without `libvulkan.so.1` still start cleanly), or SIMD CPU (Windows, Intel Macs and Linux without Vulkan). Set `language` under `[asr]` in `config.toml` (for example `"en"`, `"de"`, `"ja"`, `"ar"`, or `"auto"` for 24-language European auto-detect) to route automatically to the right model, or set `engine = "metal"`, `"vulkan"`, `"cpu"`, or `"sherpa"` to pin a backend; if `transcribe.cpp` or the GGUF model is unavailable, English dictation falls back to `sherpa-onnx`. Building from source on Linux needs `git`, `cmake`, `g++` (plus `glslc`, `spirv-headers` and `libvulkan-dev` for Vulkan support; pass `scripts/install --no-vulkan` for CPU-only).

## Using Tacita

| To | Do this |
| --- | --- |
| Dictate | **macOS:** hold **fn**, speak and release.<br>**Shortcut:** press **⌃⌥Space** (Ctrl+Alt+Space on Windows and Linux) to start and again to finish. You can also hold it and let go when you're done (on Linux, where your desktop reports the release; see [Install on Linux](#install-on-linux)).<br>**Mouse:** hover over the pill and click the microphone. |
| Dictate without cleanup | Set a **Raw dictation** shortcut in Settings › Shortcuts, or run `tacita ctl raw`. The text is pasted exactly as heard: no snippets, custom words, filler removal or AI polish. |
| Dictate hands-free | Say **"hey voice"**, speak, then say **"voice send"** to paste and press Return. |
| Take meeting notes | Hover over the pill and click the red record button. Click the pill to stop. |
| Cancel | Press **⌃⌥X** (Ctrl+Alt+X), press **Esc** while a dictation is recording or transcribing (macOS and Windows), or hover over the recording pill and click ×. |
| Paste your last dictation again | Press **⌃⌥V** (Ctrl+Alt+V), or choose **Paste last dictation** from the menu. Tacita never presses Return for it. After a restart it pastes the newest entry in History. |
| Pause listening | Press **⌃⌥T** (Ctrl+Alt+T), or use the menu. |
| Move the pill | Drag it up or down the edge of the screen. |
| Open Settings | Use the menu-bar icon (macOS) or notification-area icon (Windows), right-click the pill, or run `tacita settings`. |
| Get back text that didn't paste | Use Settings › History, or run `tacita recover` to copy the latest. |

While you speak, the pill shows a waveform of your voice and your last few words. Tacita pastes the text once, when you finish, into whatever has focus at that moment. You can change shortcuts, phrases and the default recording mode in Settings › Shortcuts.

If you already use Ctrl+Alt+V (⌃⌥V) for something else in Tacita, Paste last stays unset until you choose a shortcut for it. Esc only cancels while a dictation is recording or transcribing; the rest of the time, and during meetings, Esc reaches your apps as usual. You can turn this off in Settings › Shortcuts.

By default Tacita listens for the wake phrase, so the microphone stays open while it is idle and macOS shows its orange microphone indicator. A small keyword model processes that audio in memory. Nothing is recorded or saved until a session starts. If you'd rather not keep the microphone open, turn off Settings › Shortcuts › **Listen for the wake phrase**.

### Vocabulary, words, numbers and spoken commands

Settings › Dictation has three lists:

- **Vocabulary** fixes a mishearing you know about. When Tacita hears "kubernetees", it writes "Kubernetes". Matching is whole-word and ignores case, apostrophes, and commas, semicolons or colons between words, so "oh ill go" also matches "Oh, I'll go". The longest entry wins, and a replacement is final, so a shorter entry never rewrites part of a longer one. Settings points out entries that can never apply, such as two that differ only in case.
- **Words** lists the names and terms you use. Tacita compares what it heard with each of them by sound, using CMUdict pronunciations and a letter-to-sound model for words CMUdict lacks, and writes your spelling when one to three heard words sound close enough. On its own it only replaces words that aren't ordinary English words, and never across a sentence break. If Tacita writes a real word instead of yours, such as "dictator" for "Tacita", put that word under **Sounds like**. A hint can also be ARPAbet phonemes in brackets, such as `[AO1 R TH AE2 NG K]`, so entries from a text-to-speech pronunciation dictionary can be pasted in; separate several hints with commas. Every spelling in Vocabulary counts as one of your words too.
- **Snippets** turn a keyword said on its own into fixed text.

**Numbers** said as several words are written in digits: "twenty five" becomes 25, "one hundred and twenty" 120, and a year after "in", "since", "by" or "of" ("in nineteen eighty nine") 1989. Single number words such as "seven ships" stay words. Turn it off with Settings › Dictation › **Write numbers as digits**.

**Spoken punctuation and commands** are off by default. With them on, say "comma", "period" or "full stop", "question mark", "exclamation mark", "colon", "semicolon", "open quote", "close quote", "open paren", "close paren", "new line" or "new paragraph". Say "literal" first to get the word itself ("literal comma"). They are off by default because the words then always become punctuation: "the trial period ended" turns into "the trial. Ended".

With AI polish on, Tacita checks the polished text: if it lost a spelling from Vocabulary or Words, or a line break you dictated, Tacita pastes the cleaned text without the polish.

### Other people talking nearby

Tacita leaves out words that someone near you said while you dictated (Settings › Dictation › **Leave out other people's voices**, on by default; `filter_background` under `[dictation]`).

- **Without setup** it drops only words that were both much quieter than you and that the recognizer was unsure of. That catches faint chatter; a clearly audible neighbour mostly gets through.
- **With your voice set up** (Settings › Dictation › **Start recording**: read a short passage for 30 seconds; the Overview offers it too) it also checks, every half second while you talk, whether the voice sounds like yours. Words in a clearly different voice are dropped however loud they are; words that only might be someone else's go when they are also quieter than you or uncertain. Only a voice summary is saved (`voice.json` in the data folder), never the audio. The check uses the meeting speaker model; Settings offers to download it if it is missing. If you change microphones, Settings offers to set your voice up again.

Your own words stay whenever the signals disagree. The checks run while you talk, so finishing a dictation waits for at most one half-second check (about 15 ms). With a voice set up the speaker model uses about 100 MB more memory; without one nothing extra is loaded.

On recordings of meeting participants with other people's speech mixed in, the voice check removed 85% of the background words when the other voice was 12 dB quieter and 92% at 6 dB, and dropped none of the speaker's words when no one else talked. Around the other voice it costs some of the speaker's own words: up to 4% more of them were lost, against an error rate that fell from 50–60% to 17–18%. Someone talking over you at the same moment can still get through; a microphone close to your mouth helps most.

### Meeting notes and collaborative drafts

Meeting notes are saved as Markdown with timestamps. Speakers are numbered in the order they first speak. The words are transcribed while you record, so after you stop only the speakers remain to be told apart; each word then takes the speaker heard at that moment, and a sentence keeps one speaker unless the voice clearly changes. A voice heard for only a few seconds of a long recording is counted as the nearest speaker, since a laugh or a cough can sound like someone new.

- macOS: `~/Library/Application Support/tacita/meetings`
- Windows: `%LOCALAPPDATA%\tacita\meetings`
- Linux: `~/.local/share/tacita/meetings`

The audio recording is deleted once the transcript is safely written. Meeting notes need the speaker models: `tacita models install --meeting`.

A collaborative draft records several people on one microphone. Tacita then pastes an editable draft labelled by speaker, without pressing Return. To make it the default for the shortcut and the wake phrase, choose **Collaborative** in Settings › Shortcuts.

By default only the microphone is recorded, so voices that play through your headphones are not captured. To transcribe the other side of a call, turn on **Transcribe system audio** in Settings › Meetings (`system_audio = true` under `[meeting]`). Tacita then also records what the computer plays, on a channel of its own, and labels those voices **Remote speaker 1**, **Remote speaker 2** and so on. The two channels are never mixed. When the microphone picks up the call from your speakers, Tacita removes it with an echo canceller after the meeting, the way call apps do, using the recorded call as the reference. It then transcribes what is left, so the call is never transcribed as you while your own words are kept. On headphones the microphone holds no echo and is left as recorded. Because the microphone is transcribed again after you stop, the notes take longer to arrive than without system audio.

- macOS uses ScreenCaptureKit and needs the **Screen & System Audio Recording** permission (Settings › System). Tacita records only the sound and leaves out its own sounds.
- Windows records the default output through WASAPI loopback, following it when you switch outputs.
- Linux records the default output's monitor through PulseAudio or PipeWire, following it within a second when you switch outputs or one is unplugged or disconnected.

**Record from** (`system_device`) picks another output: on Linux any output's monitor, on Windows any output, and on macOS an input such as a virtual loopback device. If system audio can't be opened, the meeting records the microphone alone and says so.

Speaker labels are acoustic estimates, so similar voices can be merged.

### Optional AI polish and meeting summaries

Tacita works completely offline. You can optionally connect a language model for two things:

- **AI polish** (Settings › Dictation) fixes grammar, punctuation and contextual recognition errors such as homophones in short dictations. It compares the final recognizer's transcript with the live recognizer's independent hypothesis and uses your preferred vocabulary as spelling guidance.
- **Summaries** (Settings › Meetings) add a summary to meeting notes.

Any OpenAI-compatible endpoint works, and a local server keeps everything on your computer. With [Ollama](https://ollama.com):

1. Pull a chat model.
2. Set the endpoint to `http://127.0.0.1:11434`.
3. Click **Find models**. If you leave **Model** empty, Tacita uses the largest model the server has loaded.

Without an endpoint, dictation still uses the final speech model's transcript and deterministic vocabulary, filler, spacing and emoji cleanup; no language-model pass runs.

A remote endpoint receives the text it processes.

For an endpoint that needs an API key, put the **name** of an environment variable in **API key variable**, for example `OPENAI_API_KEY`. Settings never stores the key itself. The variable must be set in Tacita's own environment:

- **macOS:** launchd starts the app, so it doesn't see your shell's variables. Run `launchctl setenv OPENAI_API_KEY "…"`, then `tacita stop && tacita start`. The setting lasts until you log out.
- **Windows:** run `setx OPENAI_API_KEY "…"` once, then quit Tacita and start it again from the Start menu or Explorer. A terminal that was already open doesn't see the new variable.
- **Linux:** when the systemd unit is installed, `tacita start` runs Tacita under systemd. Run `systemctl --user set-environment OPENAI_API_KEY=…` before you start it, or put the variable in `~/.config/environment.d/`.

## Settings

![Tacita Settings, Overview page](docs/images/settings.png)

Settings opens in its own window on macOS and in your browser on Windows and Linux. Open it from the menu, by right-clicking the pill, or with `tacita settings`. It is served on a random loopback port and protected by a per-session token. Changes apply immediately.

| Page | Contents |
| --- | --- |
| Overview | Setup checklist and microphone test |
| Shortcuts | Keys, wake and end phrases, default recording mode |
| Dictation | What happens when you finish, vocabulary, words, snippets, spoken commands, AI polish, saving dictations for testing |
| Meetings | Summary endpoint and your notes |
| Appearance | Pill position, theme and waveform color |
| Models | Model status and downloads |
| History | Recent dictations and text that didn't paste |
| System | Start at login, files and data |

Settings are saved to `~/.config/tacita/config.toml` (`%APPDATA%\tacita\config.toml` on Windows). Comments and unknown keys are preserved, so you can also edit the file by hand; Tacita applies a saved edit within a few seconds, once any dictation in progress finishes. Custom words, your Words list and snippets are stored next to it in `vocabulary.json`, `words.json` and `snippets.json`.

A few settings exist only in the file:

| Key | Default | What it does |
| --- | --- | --- |
| `asr.threads` | `4` | CPU threads per recognizer. On an 8-core Ryzen 7 8845H, 8 threads brought the 90th-percentile time from stop to text from 0.58 s to 0.48 s for 30% more CPU. |
| `asr.spinning` | `false` | Lets ONNX Runtime's threads spin while they wait. On the same machine it used 2.3 times the CPU during dictation to save 34 ms at the 90th percentile. |
| `asr.blank_penalty` | `0` | Biases the final recognizer against skipping audio: fewer dropped words, more inserted ones. 0.25 was neutral on dictation; 0.5 and above dropped more words. |
| `asr.language` | `"en"` | Dictation language: `"en"`, `"auto"` (24 European languages), or any of the 30 supported ISO/BCP-47 codes (`ar`, `bg`, `cs`, `da`, `de`, `el`, `en`, `es`, `et`, `fi`, `fr`, `hr`, `hu`, `it`, `ja`, `ko`, `lt`, `lv`, `mt`, `nl`, `pl`, `pt`, `ro`, `ru`, `sk`, `sl`, `sv`, `uk`, `vi`, `zh`). Automatically routes to Parakeet English, Parakeet European, or Cohere Asia & MENA unless `asr.model` is pinned. |
| `asr.model` | `""` | Optional explicit speech model override: `"en"` (Parakeet English), `"ultra"` (Parakeet European), or `"cohere"` (Cohere Asia & MENA). |
| `asr.engine` | `"auto"` | Final recognizer backend: `"auto"` (Metal on Apple Silicon, Vulkan on Linux when available, SIMD CPU otherwise), `"metal"`, `"vulkan"`, `"cpu"`, or `"sherpa"`. |
| `audio.pre_roll` | `0.4` | Seconds of audio kept from before a key or click start. |
| `audio.release_tail` | `0.1` | Seconds of audio kept after you release the key or stop; 0.1 s keeps the end of your last word without waiting longer. |
| `audio.adaptive_release_tail` | `true` | Stops immediately on quiet releases and extends up to `audio.max_release_tail` (default `0.35` s) if speech is still trailing off. |
| `dictation.screen_context` | `true` | Extracts technical terms and names from the focused window title (Words on Screen) to boost decoding and phonetic matching. |
| `polish.clipboard_phrase` | `true` | Splices your current clipboard text verbatim when you say "my clipboard" or "paste my clipboard". |
| `exec.yolo_apps` | `[]` | Allowlist of app names where Tacita automatically presses Return after pasting, following a cancellable delay (`exec.yolo_delay_ms`, default `600` ms). |

## Command line

```
tacita start | stop | status        start, quit or inspect the background app
tacita settings                     open Settings
tacita recover                      copy the latest text that couldn't be pasted
tacita models install|verify [--multilingual] [--meeting]
tacita ctl [--print] start|stop|push|dictate|raw|meeting|collaborative|ptt|ptt-stop|cancel|toggle|paste-last|reload
tacita mcp                          run the read-only local MCP server on stdio
tacita shortcuts apply|remove       register GNOME shortcuts (Linux, GNOME 47 or older)
tacita run [--dry-run] [--input file.wav] [--no-ui]
                                     run in the foreground; --input replays a 16 kHz mono WAV
tacita render-overlay --out dir     draw every overlay state to PNG files, without a window
tacita version
```

`tacita ctl start` starts a session if none is running, and `tacita ctl stop` finishes the current one; both do nothing otherwise, so they are safe to bind to keys. (`tacita stop` quits Tacita.) `ptt` and `ptt-stop` are the same pair for hold-to-talk binds: `ptt-stop` only finishes a session that `ptt` started.

With `--print`, the command that finishes a session writes the result to standard output instead of pasting it: the text of a dictation or collaborative draft, or the path of the meeting notes. Nothing is pasted and Return is never pressed. A newline is added only in a terminal, so `tacita ctl stop --print | wtype -` types exactly the text. If the command only started a session, or none was running, it prints nothing and exits 0. If nothing was understood or the session was cancelled, it exits 1 with a message. If the command is interrupted before the text arrives, the text is kept like text that couldn't be pasted.

## Files and privacy

| What | macOS | Windows | Linux |
| --- | --- | --- | --- |
| Settings | `~/.config/tacita/` | `%APPDATA%\tacita\` | `~/.config/tacita/` |
| Models, history, meeting notes | `~/Library/Application Support/tacita/` | `%LOCALAPPDATA%\tacita\` | `~/.local/share/tacita/` |
| Log | `~/Library/Logs/tacita/tacita.log` | `%LOCALAPPDATA%\tacita\logs\tacita.log` | `~/.local/state/tacita/tacita.log`, or `journalctl --user -u tacita` under systemd |

Everything stays on your computer.

- **Audio** is processed in memory. A meeting recording is deleted once its transcript is saved.
- **History** of your dictations is kept until you delete it. You can switch it off in Settings › History.
- **Saved test dictations** are off by default. With Settings › Dictation › **Save dictations for testing** on, each dictation's audio and its recognized, live and pasted text are kept in `testset/` in the data folder until you delete them; dictations longer than 5 minutes and cancelled ones are not saved.
- **Text that couldn't be pasted** is kept for 24 hours in private files.
- **Network use.** The only outgoing connections are the model downloads and any language-model endpoint you configure.

## Troubleshooting

**The text didn't paste, or was only copied.**
- **macOS:** Tacita needs Accessibility. Click **Allow** on the pill, or turn on Tacita in System Settings › Privacy & Security › Accessibility. To always paste yourself, turn off Settings › Dictation › **Paste automatically**.
- **Windows:** Windows doesn't let an app send keystrokes to a program running as administrator, so Tacita can't paste into one. Run Tacita as administrator too, or copy the text from Settings › History.
- **Linux:** the paste shortcut couldn't be sent. Settings › Overview shows what your desktop needs:
  - On Hyprland, Sway and niri, `wtype` is installed.
  - On GNOME and KDE Plasma, **Keyboard control** is allowed. If your desktop has no Allow button there (xdg-desktop-portal older than 1.19), set up ydotool as described in [Install on Linux](#install-on-linux).
  - For ydotool: you are in the `input` group (`id -nG`), and for ydotool 1.x, `systemctl --user status ydotoold` shows the daemon running.

**Holding fn opens the emoji picker or switches the keyboard language.** Set System Settings › Keyboard › **Press 🌐 key to** to **Do Nothing**.

**Holding fn does nothing.** Accessibility is not allowed yet; see above. Settings › Overview shows what's missing.

**After updating, macOS keeps asking for permissions, or pasting stopped.** An ad hoc-signed build counts as a new app every time you rebuild it.
1. Remove Tacita from the Accessibility list with the – button.
2. Allow it again.

Or reset its permissions and restart it:

```sh
tccutil reset Accessibility com.integralinference.tacita
tccutil reset Microphone com.integralinference.tacita
```

A build signed with a Developer ID keeps its permissions across updates.

**The orange microphone dot is always on.** That is the wake phrase listener. Turn it off in Settings › Shortcuts › **Listen for the wake phrase**.

**Nothing is transcribed, or the wrong microphone is used.** Choose the input device in Settings › Overview and click **Test microphone**. On Windows, also check that microphone access is on for desktop apps in Settings › Privacy & security › Microphone; Settings › Overview shows it as not allowed when it is off.

**On Windows the shortcut does nothing.** Another app may already use it; Settings › Shortcuts says so and lets you pick another.

**On Windows the notification-area icon is missing.** It is probably in the overflow behind **^** in the taskbar. Drag it onto the taskbar to keep it visible.

**On Linux the shortcuts don't do anything.** Settings › Shortcuts shows how your desktop gets them. On GNOME 48 or later and KDE Plasma, the desktop asks you to confirm Tacita's shortcuts when it first starts: click **Add** (if you cancel, it asks again at the next start), then check the keys under Tacita in the desktop's own keyboard settings. On Hyprland, add the `global` binds that page shows. On older GNOME, apply them with `tacita shortcuts apply`, then look in GNOME Settings › Keyboard › Custom Shortcuts for an entry that conflicts with a system shortcut.

**On Linux the pill doesn't appear.** Wayland doesn't let apps place an always-on-top overlay, so the pill is an X11 window and needs XWayland. GNOME and KDE include it as standard; on Hyprland, Sway and niri, make sure XWayland is enabled (niri needs `xwayland-satellite`).

**Polish or summaries say the API key variable is unset.** The variable isn't in Tacita's environment. See [Optional AI polish and meeting summaries](#optional-ai-polish-and-meeting-summaries).

**Something else.** Run `tacita status`, then read the log listed under [Files and privacy](#files-and-privacy).

## Updating

If you installed a package, install the new one over it the same way, or run `brew upgrade --cask tacita`, then `tacita models install` (it fetches only models a new version adds; installed ones are skipped).

From a source checkout:

```sh
cd tacita
git pull
tacita stop
scripts/install           # add --desktop on Linux
tacita models install
tacita start
```

On Windows, quit Tacita (`.\tacita.exe stop`), unzip the new release (or a zip you built with `scripts/build-windows`) over the old folder, run `.\tacita.exe models install` and start **Tacita App.exe** again.

v2.1.0 adds 30-language offline support via optional multilingual GGUF models (`Parakeet European` and `Cohere Asia & MENA`, installed with `tacita models install --multilingual` or Settings › Models) alongside the default 356 MB `Parakeet English` model (`parakeet-unified-en-0.6b-ud-mxfp4-q6-gptq`). `tacita models install` updates core models automatically, and until it finishes, Tacita keeps working with the previous model on disk. Afterwards you can delete older `parakeet-unified-en-0.6b-int8-pw`, `sherpa-onnx-nemo-parakeet-unified-en-0.6b-int8-non-streaming` or `parakeet-unified-en-0.6b-gguf` folders from the models folder (shown in Settings › Models).

### Upgrading from Dictatr

Tacita used to be called Dictatr. On its first start Tacita moves Dictatr's settings and data folder (models, vocabulary, voice profile, history and meeting notes) to its own locations, so nothing is downloaded again. Remove the old app first so the two don't compete for the same shortcuts.

**macOS.** Turn off Settings › System › **Open at login** in Dictatr if you turned it on, then:

```sh
dictatr stop
brew uninstall --cask dictatr
brew install --cask integral-inference/tap/tacita
```

Allow Microphone and Accessibility for Tacita, and turn **Open at login** back on if you want it.

**Windows.** Turn off **Open at login** in Dictatr, quit it (`.\dictatr.exe stop`) and delete its folder. Unzip Tacita and start **Tacita App.exe**; turn **Open at login** back on in Tacita.

**Linux.** Stop Dictatr and disconnect its unit and GNOME extension:

```sh
dictatr stop
systemctl --user disable --now dictatr
gnome-extensions disable gnome_focus@dictatr
```

The Tacita `.deb`, `.rpm` and `tacita-bin` packages replace the `dictatr` packages. For a source install, `scripts/install` from the Tacita checkout runs these three steps for you and removes Dictatr's launcher; delete the rest of the old files listed under [Uninstall](#uninstall), with `dictatr` in place of `tacita`, when you like.

## Uninstall

**macOS.** First turn off Settings › System › **Open at login** if you turned it on. Then:

```sh
tacita stop
brew uninstall --cask tacita     # or, for a source install: rm -rf ~/Applications/"Tacita.app" ~/.local/bin/tacita
tccutil reset All com.integralinference.tacita     # forget its permissions
# Optional: delete settings, models, history, meeting notes and logs
rm -rf ~/.config/tacita ~/Library/Application\ Support/tacita ~/Library/Logs/tacita
```

**Windows.** First turn off Settings › System › **Open at login** if you turned it on. Then quit Tacita (`.\tacita.exe stop`) and delete its folder. Optionally, also delete `%APPDATA%\tacita` and `%LOCALAPPDATA%\tacita`, which hold its settings, models, history, meeting notes and logs.

**Linux.** Quit Tacita and undo what you connected:

```sh
tacita stop
tacita shortcuts remove                    # older GNOME only
systemctl --user disable --now tacita ydotoold
gnome-extensions disable gnome_focus@tacita
```

Then remove the package (`sudo apt remove tacita`, `sudo dnf remove tacita` or `sudo pacman -R tacita-bin`), or a source install:

```sh
rm -rf ~/.local/lib/tacita ~/.local/bin/tacita \
  ~/.local/share/applications/tacita.desktop \
  ~/.local/share/icons/hicolor/512x512/apps/tacita.png \
  ~/.local/share/gnome-shell/extensions/gnome_focus@tacita \
  ~/.config/systemd/user/tacita.service ~/.config/systemd/user/ydotoold.service
# Optional: delete settings, models, history, meeting notes and logs
rm -rf ~/.config/tacita ~/.local/share/tacita ~/.local/state/tacita
# If you installed the udev rule and joined the input group for Tacita:
sudo rm /etc/udev/rules.d/99-tacita-uinput.rules
sudo gpasswd -d "$USER" input
```

## How it works

Tacita is a single Go program with small native hosts.

1. **Audio capture.** [miniaudio](https://miniaud.io) (through [malgo](https://github.com/gen2brain/malgo)) records 16 kHz mono audio.
2. **Recognition**, split between `transcribe.cpp` and `sherpa-onnx`:
   - Silero VAD (`sherpa-onnx`) finds speech.
   - A keyword spotter (`sherpa-onnx`) listens for the wake and end phrases.
   - A small streaming model (`sherpa-onnx`) drives the live preview and supplies an independent transcript hypothesis.
   - Parakeet English, Parakeet European, or Cohere Asia & MENA (`transcribe.cpp` v0.6.0 on Metal, Vulkan or SIMD CPU, with `sherpa-onnx` fallback for English) produces the primary final transcript (`internal/transcript`), with custom words and Words-on-Screen terms passed into native decoder boosting. While you speak, each pause re-decodes the unfinished part together with a few seconds of what came before. A sentence becomes final once you have gone on speaking after a real pause, and the cut goes in that pause, so no word is split between decodes. Soft speech the VAD misses is still transcribed. When you stop, the decode of the last pause is reused if nothing was said after it; otherwise its words up to their last clear pause are kept and only the few seconds after them are decoded again.
   - Before each decode, the window's level is raised so that its loudest speech sits near −3 dBFS (at most 30 dB of gain; loud audio is left alone). Parakeet misses most words of speech recorded 20 dB too quietly, so a quiet microphone or a soft voice now transcribes almost as well as a loud one.
   - If the final transcript has no words (a laugh, a cough), nothing is pasted and you see "Didn't catch that". The live recognizer's text is pasted only if the final recognizer fails.
   - When AI polish is configured, the language model compares both hypotheses in context to resolve likely recognition errors without adding content.
   - For meetings, pyannote segmentation and NeMo TitaNet tell the speakers apart after you stop, and each word of the transcript made while recording takes the speaker heard when it was spoken. With system audio, [DTLN-aec](https://github.com/breizhn/DTLN-aec) (through [onnxruntime_go](https://github.com/yalue/onnxruntime_go)) first removes the call from the microphone, with the system recording lined up to the echo as its reference, and the microphone is transcribed again from the result.
3. **Pasting.** The primary text is cleaned up (vocabulary, words matched by sound, fillers, spacing, emoji and, if turned on, spoken commands), optionally polished with the alternate hypothesis and preferred spellings, and pasted through the clipboard with a synthetic ⌘V or Ctrl+V (Ctrl+Shift+V in Linux terminals). Your previous clipboard is restored afterwards. On Linux the shortcut is sent with wtype on wlroots compositors, the XDG RemoteDesktop portal on GNOME and KDE, or ydotool.
4. **Overlay.** The pill is drawn in Go (`internal/overlay`) as a display list. The macOS (CoreGraphics) and Linux (cairo/Pango) hosts replay it; on Windows, a pure-Go renderer (`internal/raster`) draws it into a layered window. Every state can be rendered to PNG without opening a window.

Native and Go dependencies:
- [transcribe.cpp](https://github.com/handy-computer/transcribe.cpp) and [ggml](https://github.com/ggml-org/ggml), MIT, run the GGUF Parakeet and Cohere final models on Metal, Vulkan or CPU.
- [sherpa-onnx-go](https://github.com/k2-fsa/sherpa-onnx), Apache-2.0, which bundles [ONNX Runtime](https://github.com/microsoft/onnxruntime), MIT.
- [malgo](https://github.com/gen2brain/malgo), Unlicense; miniaudio is MIT-0 or public domain.
- [BurntSushi/toml](https://github.com/BurntSushi/toml), MIT.
- [onnxruntime_go](https://github.com/yalue/onnxruntime_go), MIT, runs the echo canceller on the bundled ONNX Runtime.
- [godbus/dbus](https://github.com/godbus/dbus), BSD-2-Clause, used on Linux only.
- [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys), [x/image](https://pkg.go.dev/golang.org/x/image) and [x/text](https://pkg.go.dev/golang.org/x/text), BSD-3-Clause, used on Windows only.

The installers copy every linked module's license into the app.

## Development

```sh
go vet ./... && go test ./...      # speech tests use the installed models and skip without them
go run ./cmd/tacita run --dry-run --input speech.wav   # full pipeline from a 16 kHz WAV; nothing is pasted
go run ./cmd/tacita render-overlay --out /tmp/overlay  # overlay states as PNG files
scripts/build-macos-app [outdir]   # build the macOS bundle and its release zip
scripts/build-windows [outdir]     # build the Windows zip (cross-compiles with mingw-w64)
scripts/build-linux --docker       # dist/: Linux tarball, .deb and .rpm (add --arch aarch64 for 64-bit Arm)
scripts/version                    # the release version, from VERSION
```

To release, set `VERSION`, push a tag `v<VERSION>`, and wait for the pipeline: it builds the Linux, Windows (and, with the `MACOS_BUILD` CI variable on a macOS runner, macOS) artifacts and creates the GitLab release. Then run `scripts/update-packaging <VERSION>` and push `packaging/aur/tacita-bin` to the AUR and `packaging/homebrew/Casks/tacita.rb` to the tap.

On macOS you can make a test recording with `say -v Samantha --data-format=LEI16@16000 -o speech.wav "Hey voice. Testing one two three. Voice send."`.

## License

Tacita is released under the [Apache License 2.0](LICENSE), copyright 2026 Integral Inference Incorporated and Trinity Inference Systems Incorporated.

The license covers Tacita's own code. The speech models are downloaded from their hosts under their own terms: NVIDIA Open Model License, CC-BY-4.0, Apache-2.0 or MIT, depending on the model. See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) before you redistribute model files.
