package voice

import "strings"

func AudioSDP(s string) bool {
	if len(s) > 8192 || !strings.HasPrefix(s, "v=0\r\n") {
		return false
	}
	audio := false
	for line := range strings.SplitSeq(s, "\r\n") {
		if strings.ContainsAny(line, "\x00\r\n") {
			return false
		}
		if strings.HasPrefix(line, "m=") {
			if audio || !strings.HasPrefix(line, "m=audio ") {
				return false
			}
			audio = true
		}
	}
	return audio
}
