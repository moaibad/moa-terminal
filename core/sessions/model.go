package sessions

import (
	"context"
	"errors"
	"time"

	"moa/core/providers"
)

// switchTimeout bounds a whole in-place model switch: opening the agent's
// picker, searching, and the confirmation on its screen.
const switchTimeout = 15 * time.Second

var (
	errNoSwitch       = errors.New("this agent switches models by restarting the tab")
	errSwitchWhenBusy = errors.New("the agent is working: switch the model once it is done")
)

// SwitchModel switches a running session's model in the agent's own picker
// (providers.ModelSwitcher), keeping the conversation and the process. It
// types into the TUI, so it takes the input lock and checks the screen
// first, like a message.
func (m *Manager) SwitchModel(ctx context.Context, id, model string) error {
	s, err := m.running(id)
	if err != nil {
		return err
	}
	sw, ok := s.provider.(providers.ModelSwitcher)
	if !ok {
		return errNoSwitch
	}
	if model == "" {
		return errors.New("no model given")
	}
	if busy, known := s.Turn(); known && busy {
		return errSwitchWhenBusy
	}
	ctx, cancel := context.WithTimeout(ctx, switchTimeout)
	defer cancel()
	err = s.WithInputLock(ctx, func() error {
		if err := screenBlocks(s, false); err != nil {
			return err
		}
		return sw.SwitchModel(ctx, s, model)
	})
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.info.Model = model
	s.info.ModelName = model
	s.ref.ModelSetAt = time.Now()
	s.mu.Unlock()
	m.emitUpdated(s)
	return nil
}
