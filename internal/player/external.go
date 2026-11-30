package player

import (
	"errors"
	"os/exec"
	"runtime"
	"strings"
)

// LaunchExternalPlayer opens streamURL in a user-configured external player (e.g. IINA, mpv, vlc)
// or the operating system's default handler when playerCmd is empty.
func LaunchExternalPlayer(playerCmd, streamURL string) error {
	streamURL = strings.TrimSpace(streamURL)
	if streamURL == "" {
		return errors.New("播放地址为空")
	}
	playerCmd = strings.TrimSpace(playerCmd)

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		if playerCmd == "" {
			cmd = exec.Command("open", streamURL)
		} else if strings.HasSuffix(strings.ToLower(playerCmd), ".app") || !strings.Contains(playerCmd, "/") && (strings.EqualFold(playerCmd, "iina") || strings.EqualFold(playerCmd, "vlc") || strings.EqualFold(playerCmd, "quicktime player")) {
			cmd = exec.Command("open", "-a", playerCmd, streamURL)
		} else {
			cmd = exec.Command(playerCmd, streamURL)
		}
	case "windows":
		if playerCmd == "" {
			cmd = exec.Command("cmd", "/c", "start", "", streamURL)
		} else {
			cmd = exec.Command(playerCmd, streamURL)
		}
	default:
		if playerCmd == "" {
			cmd = exec.Command("xdg-open", streamURL)
		} else {
			cmd = exec.Command(playerCmd, streamURL)
		}
	}
	return cmd.Start()
}
