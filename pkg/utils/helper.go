package utils

import (
	"fmt"
	"net"
)

func SendToCollector(data []byte, collectorAddr string) error {
	conn, err := net.Dial("tcp", collectorAddr)
	if err != nil {
		return fmt.Errorf("failed to connect to collector: %v", err)
	}
	defer conn.Close()

	// Add newline as delimiter
	data = append(data, '\n')

	_, err = conn.Write(data)
	if err != nil {
		return fmt.Errorf("failed to send data: %v", err)
	}

	return nil
}
