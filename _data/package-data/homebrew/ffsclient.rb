class Ffsclient < Formula

  desc     " A cli for firefox-sync (firefox bookmarks, passwords, account, ...) "
  homepage "https://github.com/Mikescher/firefox-sync-client"

  on_intel do
    url    "https://github.com/Mikescher/firefox-sync-client/releases/download/v<<version>>/ffsclient_macos-amd64"
    sha256 "<<shahash_amd64>>"
  end

  on_arm do
    url    "https://github.com/Mikescher/firefox-sync-client/releases/download/v<<version>>/ffsclient_macos-arm64"
    sha256 "<<shahash_arm64>>"
  end

  def install
    bin.install Dir["ffsclient_macos-*"].first => "ffsclient"
  end

  test do
    assert true
  end

end