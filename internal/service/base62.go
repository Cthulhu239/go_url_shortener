package service

const Base62string string = "aZ0bY1cX2dW3eV4fU5gT6hS7iR8jQ9kPmAoBnCmDlEkFjGiHhIgJfKeLd"

func Base62_encode(index int) string{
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