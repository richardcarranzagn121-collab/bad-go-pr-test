package main

var cache = make(map[string]string)

func Set(key, value string) {
	cache[key] = value
}

func Get(key string) string {
	return cache[key]
}
