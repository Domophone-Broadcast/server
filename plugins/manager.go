package plugins

import (
	"os"
	"path/filepath"
	"server/features/device"

	"github.com/dop251/goja"
)

type Manager struct {
	VM        *goja.Runtime
	callbacks map[string][]goja.Callable
}

var instance *Manager

func Init() *Manager {
	instance = RegisterManager()
	return instance
}

func Instance() *Manager {
	return instance
}

func RegisterManager() *Manager {
	vm := goja.New()
	m := &Manager{
		VM:        vm,
		callbacks: make(map[string][]goja.Callable),
	}
	m.registerAll()
	m.registerEvents()
	return m
}

func (m *Manager) registerAll() {
	Register(m.VM)
	device.Register(m.VM)
}

func (m *Manager) registerEvents() {
	events := []string{"onDoorbell", "onDeviceUpdate", "onInit"}

	for _, event := range events {
		eventName := event
		m.VM.Set(eventName, func(call goja.FunctionCall) goja.Value {
			fn, ok := goja.AssertFunction(call.Argument(0))
			if !ok {
				panic(m.VM.NewTypeError("arg must be a function"))
			}

			m.callbacks[eventName] = append(m.callbacks[eventName], fn)
			return goja.Undefined()
		})
	}

}

func (m *Manager) Emit(event string, args ...interface{}) {
	callbacks, exists := m.callbacks[event]
	if !exists {
		return
	}

	for _, fun := range callbacks {
		gojaArgs := make([]goja.Value, len(args))
		for i, arg := range args {
			gojaArgs[i] = m.VM.ToValue(arg)
		}

		_, err := fun(goja.Undefined(), gojaArgs...)
		if err != nil {
			logger.Error("Error with event", "event", event)
		}
	}
}

func (m *Manager) LoadPlugins(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		panic(err)
	}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".js" {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		script, err := os.ReadFile(path)
		if err != nil {
			logger.Error("error reading")
		}

		_, err = m.VM.RunString(string(script))
		if err != nil {
			logger.Error("error parsing or running plug")
		}

		logger.Info("Loaded plugin :", "filename", entry.Name())
	}

	return nil
}
