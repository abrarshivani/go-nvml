package nvml

func GetDeviceCount() (int, Return) {
	var count uint32
	ret := nvmlDeviceGetCount(&count)
	return int(count), ret
}
