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

func RunMapReduceWithFiles(
	documents []Document,
	numSplits int,
	numReducers int,
	dir string,
	mapper MapFunction,
	reducer ReduceFunction,
) (map[string]string, error) {
	result := make(map[string]string)

	splits, err := SplitDocuments(documents, numSplits)
	if err != nil {
		return nil, err
	}

	mapOutputs := make([][]string, len(splits))

	for mapTaskID, split := range splits {
		pairs := ExecuteMapTask(split, mapper)

		partitions, err := PartitionIntermediate(pairs, numReducers)
		if err != nil {
			return nil, err
		}

		paths, err := WriteIntermediateFiles(mapTaskID, partitions, dir)
		if err != nil {
			return nil, err
		}

		mapOutputs[mapTaskID] = paths
	}

	for reducerID := 0; reducerID < numReducers; reducerID++ {
		var reducerInput []KeyValue

		for mapTaskID := range splits {
			path := mapOutputs[mapTaskID][reducerID]

			pairs, err := ReadIntermediateFile(path)
			if err != nil {
				return nil, err
			}

			reducerInput = append(reducerInput, pairs...)
		}

		reduced := ExecuteReduceTask(reducerInput, reducer)

		for key, value := range reduced {
			result[key] = value
		}
	}
	return result, nil
}
