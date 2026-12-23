package handlers

import "context"

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	if len(outputs) == 0 {
		return nil
	}

	index := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, opened := <-input:
			if !opened {
				return nil
			}

			select {
			case outputs[index%len(outputs)] <- data:
			case <-ctx.Done():
				return nil
			}

			index++
		}
	}
}
