package main

func Run(documents []Document, mapper MapFunction, reducer ReduceFunction) map[string]string {
	// 1. initialize the final result map
	result := make(map[string]string)

	// 2. map phase: collect intermediate key-value pairs
	var intermediate []KeyValue

	for _, doc := range documents {
		pairs := mapper(doc.Key, doc.Value)
		intermediate = append(intermediate, pairs...)
	}

	// 3. shuffle phase: group values by their keys
	grouped := make(map[string][]string)

	for _, pair := range intermediate {
		grouped[pair.Key] = append(grouped[pair.Key], pair.Value)
	}

	// 4. reduce phase: process each group
	for key, values := range grouped {
		result[key] = reducer(key, values)
	}

	return result
}
