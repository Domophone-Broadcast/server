package main

var serverPaths = GetServerPaths()
var devices = readDevicesConfig()

func main() {
	//dirs := GetServerPaths()

	generateServerDefaults()

	addDeviceEntry("192.168.0.100")
	addChimeEntry("test.wav")

	newD := Device{
		IpAdr:  "192.168.0.100",
		Volume: "1.0",
		Name:   "test",
		Groups: []string{},
	}

	devices.addNew(newD)

}
