cask "tacita" do
  version "2.1.2"
  sha256 "85815fd8856e8c4f67338aebca83f03eba68ce70a0f7463d82faa5a8b3eeeb4b"

  url "https://gitlab.com/api/v4/projects/integral-inference%2Ftacita/packages/generic/tacita/#{version}/tacita-#{version}-macos-arm64.zip"
  name "Tacita"
  desc "Local dictation, meeting notes and collaborative drafts"
  homepage "https://gitlab.com/integral-inference/tacita"

  livecheck do
    url "https://gitlab.com/integral-inference/tacita.git"
    strategy :git
  end

  depends_on arch: :arm64
  depends_on macos: ">= :ventura"

  app "Tacita.app"
  binary "#{appdir}/Tacita.app/Contents/MacOS/tacita"

  uninstall quit: "com.integralinference.tacita"

  zap trash: [
    "~/.config/tacita",
    "~/Library/Application Support/tacita",
    "~/Library/Caches/tacita",
    "~/Library/Logs/tacita",
  ]

  caveats <<~EOS
    Tacita is signed ad hoc, not with an Apple Developer ID, so Gatekeeper
    refuses to open it at first. Either allow it in System Settings ›
    Privacy & Security › Open Anyway after the first launch attempt, or run:
      xattr -dr com.apple.quarantine "#{appdir}/Tacita.app"

    macOS ties the Microphone and Accessibility permissions to the signature,
    so grant them again after each upgrade.

    Download the speech models before the first start:
      tacita models install
  EOS
end
