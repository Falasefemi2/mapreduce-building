package main

func GroupByKey(pairs []KeyValue) map[string][]string {
	values := make(map[string][]string)

	for _, p := range pairs {
		values[p.key] = append(values[p.key], p.value)
	}

	return values
}
