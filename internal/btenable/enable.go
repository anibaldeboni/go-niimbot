package btenable

import (
	"strings"
	"sync"

	tinybt "tinygo.org/x/bluetooth"
)

var (
	defaultEnableMu sync.Mutex
	defaultEnabled  bool
)

func Enable(adapter *tinybt.Adapter) error {
	if adapter == nil {
		return nil
	}

	if adapter == tinybt.DefaultAdapter {
		defaultEnableMu.Lock()
		defer defaultEnableMu.Unlock()

		if defaultEnabled {
			return nil
		}

		err := adapter.Enable()
		if ignoreEnableErr(err) {
			defaultEnabled = true
			return nil
		}
		if err != nil {
			return err
		}

		defaultEnabled = true
		return nil
	}

	err := adapter.Enable()
	if ignoreEnableErr(err) {
		return nil
	}
	return err
}

func ignoreEnableErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "already calling enable function")
}
