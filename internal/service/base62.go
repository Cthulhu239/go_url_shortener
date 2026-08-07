package service

const Base62string string = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func base62_encode(index int) string{
	if index == 0{
		return "0"
	}
    ret := ""
	for index > 0{
        num := index % 62;
		index /= 62;
		ret = string(Base62string[num]) + ret
	}
	return ret;
}