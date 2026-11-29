package config

import (
	"encoding/json"
	"fmt"
	"os"

	"sailsnitch/daemon/log"
)

func LoadTaskData(path string) (TaskData, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return TaskData{}, fmt.Errorf("error opening task file %s: %s", path, err)
	}
	log.Trace("LoadTaskData: %s -> %s", path, string(raw))

	var taskConf TaskData
	err = json.Unmarshal(raw, &taskConf)
	if err != nil {
		return TaskData{}, fmt.Errorf("error unmarshalling task file %s: %s", path, err)
	}

	return taskConf, nil
}
