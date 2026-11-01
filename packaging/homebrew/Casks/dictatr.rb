cask "dictatr" do
  version "2.1.0"
  sha256 :no_check

  url "https://gitlab.com/api/v4/projects/integral-inference%2Fdictatr/packages/generic/dictatr/#{version}/dictatr-#{version}-macos-arm64.zip"
  name "Dictatr"
  desc "Local dictation, meeting notes and collaborative drafts"
  homepage "https://gitlab.com/integral-inference/dictatr"

  livecheck do
    url "https://gitlab.com/integral-inference/dictatr.git"
    strategy :git
  end

  depends_on arch: :arm64
  depends_on macos: ">= :ventura"

  app "Dictatr.app"
  binary "#{appdir}/Dictatr.app/Contents/MacOS/dictatr"

  uninstall quit: "com.integralinference.dictatr"

  zap trash: [
    "~/.config/dictatr",
    "~/Library/Application Support/dictatr",
    "~/Library/Caches/dictatr",
    "~/Library/Logs/dictatr",
  ]

  caveats <<~EOS
    Dictatr is signed ad hoc, not with an Apple Developer ID, so Gatekeeper
    refuses to open it at first. Either allow it in System Settings ›
    Privacy & Security › Open Anyway after the first launch attempt, or run:
      xattr -dr com.apple.quarantine "#{appdir}/Dictatr.app"

    macOS ties the Microphone and Accessibility permissions to the signature,
    so grant them again after each upgrade.

    Download the speech models before the first start:
      dictatr models install
  EOS
end
