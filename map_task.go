package main

func ExecuteMapTask(documents []Document, mapper MapFunction) []KeyValue {
	intermediate := make([]KeyValue, 0)

	for _, doc := range documents {
		pairs := mapper(doc.Key, doc.Value)
		intermediate = append(intermediate, pairs...)
	}
	return intermediate
}
