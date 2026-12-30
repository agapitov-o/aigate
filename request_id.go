package main

import "strconv"

func generateRequestID(
	index int,
	provider string,
	userID int64,
) string {
	var buf [64]byte

	data := buf[:0]

	data = strconv.AppendInt(data, int64(index), 10)
	data = append(data, '-')
	data = append(data, provider...)
	data = append(data, '-')
	data = strconv.AppendInt(data, userID, 10)

	return string(data)
}
