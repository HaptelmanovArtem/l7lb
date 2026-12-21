package helpers

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func EnvMust(key string) string {
	str := os.Getenv(key)
	if str == "" {
		panic(fmt.Errorf("Missing env variable for the Key = %s", key))
	}

	return str
}

func EnvMustBool(key string) bool {
	str := EnvMust(key)

	res, err := strconv.ParseBool(str)
	if err != nil {
		panic(err)
	}

	return res
}

func EnvMustStrArray(key string) []string {
	str := EnvMust(key)

	res := strings.Split(str, ",")

	if len(res) == 0 {
		panic(fmt.Errorf("Empty array received for Key = %s", key))
	}

	return res
}
