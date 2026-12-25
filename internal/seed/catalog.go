package seed

type demoDriver struct {
	Key, UserKey, Name, Email, License, Phone string
}

type demoVehicle struct {
	Key, Plate, Type, Status, DriverKey, RouteKey string
	W, H                                          int
}

func demoDrivers() []demoDriver {
	return []demoDriver{
		{"drv-1", "driver-1", "Ramesh Yadav", "driver1@demo.addyatra.in", "MP04-DEMO-1001", "+919800000101"},
		{"drv-2", "driver-2", "Suresh Verma", "driver2@demo.addyatra.in", "MP04-DEMO-1002", "+919800000102"},
		{"drv-3", "driver-3", "Imran Khan", "driver3@demo.addyatra.in", "MP04-DEMO-1003", "+919800000103"},
		{"drv-4", "driver-4", "Kavita Nair", "driver4@demo.addyatra.in", "MP04-DEMO-1004", "+919800000104"},
		{"drv-5", "driver-5", "Deepak Singh", "driver5@demo.addyatra.in", "MP04-DEMO-1005", "+919800000105"},
		{"drv-6", "driver-6", "Farhan Ali", "driver6@demo.addyatra.in", "MP04-DEMO-1006", "+919800000106"},
		{"drv-7", "driver-7", "Anil Gupta", "driver7@demo.addyatra.in", "MP04-DEMO-1007", "+919800000107"},
	}
}

func demoVehicles() []demoVehicle {
	return []demoVehicle{
		{"veh-1", "MP04-AB-1001", "mini_truck", "active", "drv-1", "route-hoshi", 150, 75},
		{"veh-2", "MP04-AB-1002", "van", "active", "drv-2", "route-kolar", 140, 70},
		{"veh-3", "MP04-AB-1003", "mini_truck", "active", "drv-3", "route-mpnagar", 160, 80},
		{"veh-4", "MP04-AB-1004", "van", "inactive", "drv-4", "route-newmarket", 130, 65},
		{"veh-5", "MP04-AB-1005", "mini_truck", "maintenance", "drv-5", "route-arera", 155, 78},
		{"veh-6", "MP04-AB-1006", "van", "active", "drv-6", "route-bhel", 145, 72},
		{"veh-7", "MP04-AB-1007", "mini_truck", "active", "drv-7", "route-lalghati", 150, 75},
	}
}

func demoVehicleByKey(key string) (demoVehicle, bool) {
	for _, v := range demoVehicles() {
		if v.Key == key {
			return v, true
		}
	}
	return demoVehicle{}, false
}

func activeDemoVehicles() []demoVehicle {
	var out []demoVehicle
	for _, v := range demoVehicles() {
		if v.Status == "active" {
			out = append(out, v)
		}
	}
	return out
}

func approvedAdKey(businessKey string) string {
	return "ad-" + businessKey + "-1"
}
