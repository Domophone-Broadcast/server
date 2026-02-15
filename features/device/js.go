package device

import (
	"server/utils"

	"github.com/dop251/goja"
)

func Register(vm *goja.Runtime) {
	device := vm.NewObject()
	vm.Set("device", device)

	device.Set("getById", func(call goja.FunctionCall) goja.Value {
		id := call.Argument(0)
		var device Device

		err := utils.Database.Where("id = ?", id).First(&device)
		if err.Error != nil {
			return vm.ToValue(goja.Undefined())
		}

		return vm.ToValue(device)
	})
}