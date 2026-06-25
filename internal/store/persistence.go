package store

import (
	"encoding/json"
	"fmt"
	"os"
	"persona-os/internal/types"
)

func Load[P types.Persistent](p P) P {
	path := fmt.Sprintf("%s/%s.json", getPath(p.GetType()), p.GetId().String())
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	err = json.Unmarshal(data, p)
	if err != nil {
		panic(err)
	}
	return p
}

func Save[P types.Persistent](p P) {
	data, err := marshalJSON(p)
	if err != nil {
		panic(err)
	}
	os.WriteFile(fmt.Sprintf("%s/%s.json", getPath(p.GetType()), p.GetId().String()), data, 0644)
}
