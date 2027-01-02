package main

func GroupByKey(pairs []KeyValue) map[string][]string {
	values := make(map[string][]string)

	for _, p := range pairs {
		values[p.Key] = append(values[p.Key], p.Value)
	}

	return values
}

func ExecuteReduceTask(pairs []KeyValue, reducer ReduceFunction) map[string]string {
	result := make(map[string]string)
	group := GroupByKey(pairs)

	for key, value := range group {
		reducedValue := reducer(key, value)
		result[key] = reducedValue
	}

	return result
}
