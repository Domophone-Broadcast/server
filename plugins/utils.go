package plugins

import (
	"github.com/dop251/goja"
)

func Register(vm *goja.Runtime) {
	utils := vm.NewObject()
	vm.Set("utils", utils)

	utils.Set("logInfo", func(call goja.FunctionCall) goja.Value {
		arg0 := call.Argument(0)

		logger.Info(arg0.String())
		return vm.ToValue(true)
	})

	utils.Set("logWarn", func(call goja.FunctionCall) goja.Value {
		arg0 := call.Argument(0)
		logger.Warn(arg0.String())
		return vm.ToValue(true)
	})

	utils.Set("logError", func(call goja.FunctionCall) goja.Value {
		arg0 := call.Argument(0)

		logger.Error(arg0.String())
		return vm.ToValue(true)
	})
}
