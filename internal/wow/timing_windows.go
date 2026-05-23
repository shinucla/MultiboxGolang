//go:build windows

package wow

import "time"

const preActionWait = 1 * time.Second

func waitPreAction() {
	time.Sleep(preActionWait)
}
