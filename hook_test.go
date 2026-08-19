package nvml

// GetDeviceCount returns the number of GPUs available on the system.
// It queries the NVML library and returns an integer count.
func GetDeviceCount() (int, Return) {
	// count stores the number of devices found
	var count uint32
	ret := nvmlDeviceGetCount(&count)
	return int(count), ret
}
