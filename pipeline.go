package main

func RunMapReduce(
	documents []Document,
	numSplits int,
	numReducers int,
	mapper MapFunction,
	reducer ReduceFunction,
) (map[string]string, error) {
	result := make(map[string]string)

	splits, err := SplitDocuments(documents, numSplits)
	if err != nil {
		return nil, err
	}

	var intermediate []KeyValue

	for _, split := range splits {
		pairs := ExecuteMapTask(split, mapper)
		intermediate = append(intermediate, pairs...)
	}

	partition, err := PartitionIntermediate(intermediate, numReducers)
	if err != nil {
		return nil, err
	}

	for _, p := range partition {
		reduced := ExecuteReduceTask(p, reducer)
		for key, value := range reduced {
			result[key] = value
		}
	}

	return result, nil
}
