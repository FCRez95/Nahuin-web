package transport

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

var (
	ErrMonsterStateSelectionEmpty    = errors.New("monster state selection is empty")
	ErrMonsterStateSelectionTooLarge = errors.New("monster state selection exceeds entry limit")
	ErrMonsterStateFrameTooLarge     = errors.New("monster state frame exceeds byte limit")
	ErrMonsterStateFragmentInvalid   = errors.New("monster state fragment is invalid JSON")
)

var (
	monsterStatePrefix = []byte(`{"type":"monster_state","payload":{"monsters":[`)
	monsterStateSuffix = []byte(`]}}`)
)

func assembleMonsterState(
	fragments [][]byte,
	maxEntries int,
	maxFrameBytes int,
) ([]byte, error) {
	if len(fragments) == 0 {
		return nil, ErrMonsterStateSelectionEmpty
	}
	if maxEntries <= 0 || len(fragments) > maxEntries {
		return nil, ErrMonsterStateSelectionTooLarge
	}

	size := len(monsterStatePrefix) + len(monsterStateSuffix)
	for index, fragment := range fragments {
		if !json.Valid(fragment) {
			return nil, fmt.Errorf(
				"%w at index %d",
				ErrMonsterStateFragmentInvalid,
				index,
			)
		}
		size += len(fragment)
		if index > 0 {
			size++
		}
	}
	if maxFrameBytes <= 0 || size > maxFrameBytes {
		return nil, ErrMonsterStateFrameTooLarge
	}

	var buffer bytes.Buffer
	buffer.Grow(size)
	buffer.Write(monsterStatePrefix)
	for index, fragment := range fragments {
		if index > 0 {
			buffer.WriteByte(',')
		}
		buffer.Write(fragment)
	}
	buffer.Write(monsterStateSuffix)
	return buffer.Bytes(), nil
}
