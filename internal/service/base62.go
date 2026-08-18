package service

const Base62String = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func Base62_encode(index int) string{
	if index == 0{
		return "0"
	}
    ret := ""
	for index > 0{
        num := index % 62;
		index /= 62;
		ret = string(Base62String[num]) + ret
	}
	return ret;
}